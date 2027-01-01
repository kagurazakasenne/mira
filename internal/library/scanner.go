package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"mira/internal/media"
	"mira/internal/model"
	"mira/internal/store"
)

const looseAlbumName = "散片"

type scanCandidate struct {
	abs         string
	rel         string
	albumFolder string
	size        int64
	mtime       int64 // unix nanoseconds
	id          string
}

type scanPlan struct {
	lib           model.Library
	candidates    []scanCandidate
	seenFolders   map[string]bool
	folderTimes   map[string]int64
	hasRootPhotos bool
	complete      bool
	errors        []string
}

type scanResult struct {
	cand   scanCandidate
	photo  *model.Photo
	status string // added | updated | skipped | failed
	err    error
}

// runScan performs the only operation in Mira that walks a photo library.
// It reads each new/changed file once, writes SSD caches, and updates the index.
func (m *Manager) runScan(ctx context.Context, job *model.ScanJob, libs []model.Library) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("scan panic", "panic", r)
			m.finishJob("error", fmt.Sprintf("整理过程出现内部错误：%v", r))
		}
	}()

	slog.Info("scan started", "job", job.ID, "libraries", len(libs))
	plans := make([]scanPlan, 0, len(libs))
	total := 0
	for _, lib := range libs {
		if ctx.Err() != nil {
			m.finishJob("canceled", "")
			return
		}
		m.updateJob(func(j *model.ScanJob) {
			j.Phase = "walking"
			j.Current = lib.Name
		})
		plan, err := walkLibrary(ctx, lib, m.cfg.MaxImageMB)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				m.finishJob("canceled", "")
				return
			}
			m.addJobError(fmt.Sprintf("%s：%v", lib.Name, err))
			slog.Warn("scan skipped library", "library", lib.Name, "error", err)
			continue
		}
		for _, e := range plan.errors {
			m.addJobError(fmt.Sprintf("%s：%s", lib.Name, e))
		}
		plans = append(plans, plan)
		total += len(plan.candidates)
	}
	if ctx.Err() != nil {
		m.finishJob("canceled", "")
		return
	}
	m.updateJob(func(j *model.ScanJob) {
		j.Total = total
		j.Phase = "indexing"
	})

	processed := 0
	lastSave := time.Now()
	for i := range plans {
		if ctx.Err() != nil {
			m.finishJob("canceled", "")
			return
		}
		plan := &plans[i]
		lib := plan.lib

		// Register every visible top-level folder as an album, even if it is empty:
		// creating a folder outside Mira and organizing once is enough.
		for folder := range plan.seenFolders {
			m.store.EnsureAlbum(lib.ID, folder, folder, plan.folderTimes[folder])
		}
		if plan.hasRootPhotos {
			m.store.EnsureAlbum(lib.ID, "", looseAlbumName, 0)
		}

		existingList := m.store.PhotosOfLibrary(lib.ID)
		existing := make(map[string]model.Photo, len(existingList))
		for _, p := range existingList {
			existing[p.ID] = p
		}
		seen := make(map[string]bool, len(plan.candidates))

		results := m.indexCandidates(ctx, lib, plan.candidates, existing)
		for res := range results {
			seen[res.cand.id] = true
			processed++
			switch res.status {
			case "added":
				m.store.UpsertPhoto(*res.photo)
				m.updateJob(func(j *model.ScanJob) {
					j.Processed = processed
					j.Added++
					j.Current = res.cand.rel
				})
			case "updated":
				m.store.UpsertPhoto(*res.photo)
				m.updateJob(func(j *model.ScanJob) {
					j.Processed = processed
					j.Updated++
					j.Current = res.cand.rel
				})
			case "skipped":
				m.updateJob(func(j *model.ScanJob) {
					j.Processed = processed
					j.Skipped++
				})
			case "failed":
				m.updateJob(func(j *model.ScanJob) {
					j.Processed = processed
					j.Failed++
					j.Current = res.cand.rel
				})
				msg := "无法读取"
				if res.err != nil {
					msg = res.err.Error()
				}
				m.addJobError(fmt.Sprintf("%s：%s", res.cand.rel, truncateRunes(msg, 120)))
			}
			if processed%25 == 0 || time.Since(lastSave) > 2*time.Second {
				if err := m.store.Save(); err != nil {
					slog.Error("save scan progress", "error", err)
				}
				lastSave = time.Now()
			}
		}

		if ctx.Err() != nil {
			_ = m.store.Save()
			m.finishJob("canceled", "")
			return
		}

		removed := 0
		// Only reconcile deletions when the walk finished cleanly; an unreadable
		// subfolder must never make its photos disappear from the index.
		if plan.complete {
			for id := range existing {
				if seen[id] {
					continue
				}
				m.store.DeletePhoto(id)
				m.store.RemoveCache(id)
				removed++
			}
		}
		if plan.complete {
			// An unreadable folder must never make its (possibly empty) album vanish.
			m.store.PruneAlbums(lib.ID, plan.seenFolders)
		}
		m.store.SetLibraryScanTime(lib.ID, time.Now().Unix())
		if removed > 0 {
			m.updateJob(func(j *model.ScanJob) { j.Removed += removed })
		}
		if err := m.store.Save(); err != nil {
			slog.Error("save index after library scan", "library", lib.Name, "error", err)
		}
		lastSave = time.Now()
	}

	if ctx.Err() != nil {
		m.finishJob("canceled", "")
		return
	}
	m.updateJob(func(j *model.ScanJob) { j.Phase = "saving" })
	m.finishJob("done", "")
}

func (m *Manager) addJobError(msg string) {
	m.updateJob(func(j *model.ScanJob) {
		if len(j.Errors) < 12 {
			j.Errors = append(j.Errors, msg)
		}
	})
}

// indexCandidates runs a small bounded worker pool. Concurrency is capped by
// SCAN_WORKERS so decoding large photos never spikes memory unpredictably.
func (m *Manager) indexCandidates(ctx context.Context, lib model.Library, cands []scanCandidate, existing map[string]model.Photo) <-chan scanResult {
	out := make(chan scanResult)
	jobs := make(chan scanCandidate)
	workers := m.cfg.ScanWorkers
	if workers < 1 {
		workers = 1
	}
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range jobs {
				var old *model.Photo
				if p, ok := existing[c.id]; ok {
					cp := p
					old = &cp
				}
				out <- m.processCandidate(lib, c, old)
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, c := range cands {
			select {
			case jobs <- c:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func (m *Manager) processCandidate(lib model.Library, c scanCandidate, old *model.Photo) scanResult {
	thumbPath := m.store.ThumbPath(c.id)
	previewPath := m.store.PreviewPath(c.id)
	if old != nil && old.Size == c.size && old.ModTime == c.mtime && fileExists(thumbPath) && fileExists(previewPath) {
		return scanResult{cand: c, status: "skipped"}
	}
	md := media.ReadMetadata(c.abs)
	rendered, err := media.ProcessImage(c.abs, thumbPath, previewPath, m.cfg.ThumbSize, m.cfg.PreviewSize, m.cfg.JPEGQuality)
	if err != nil {
		return scanResult{cand: c, status: "failed", err: err}
	}
	takenAt := time.Unix(0, c.mtime).Unix()
	takenSource := "file"
	if md.HasTakenAt && md.TakenAt.Unix() > 0 {
		takenAt = md.TakenAt.Unix()
		takenSource = "exif"
	}
	ext := filepath.Ext(c.rel)
	title := strings.TrimSuffix(filepath.Base(c.rel), ext)
	p := &model.Photo{
		ID:          c.id,
		LibraryID:   lib.ID,
		RelPath:     c.rel,
		AlbumID:     store.AlbumID(lib.ID, c.albumFolder),
		FileName:    filepath.Base(c.rel),
		Title:       title,
		Width:       rendered.Width,
		Height:      rendered.Height,
		Aspect:      float64(rendered.Width) / float64(rendered.Height),
		Size:        c.size,
		ModTime:     c.mtime,
		TakenAt:     takenAt,
		TakenSource: takenSource,
		CameraMake:  md.Make,
		CameraModel: md.Model,
		Lens:        md.Lens,
		Aperture:    md.Aperture,
		Shutter:     md.Shutter,
		ISO:         md.ISO,
		FocalLength: md.Focal,
		Lat:         md.Lat,
		Lon:         md.Lon,
		Altitude:    md.Altitude,
		Color:       rendered.Color,
		IndexedAt:   time.Now().Unix(),
	}
	if md.Lat != nil && md.Lon != nil {
		p.Place = media.ResolvePlace(*md.Lat, *md.Lon)
	}
	status := "added"
	if old != nil {
		status = "updated"
	}
	return scanResult{cand: c, photo: p, status: status}
}

func walkLibrary(ctx context.Context, lib model.Library, maxImageMB int64) (scanPlan, error) {
	plan := scanPlan{
		lib:         lib,
		seenFolders: make(map[string]bool),
		folderTimes: make(map[string]int64),
		complete:    true,
	}
	root := filepath.Clean(lib.Path)
	info, err := os.Stat(root)
	if err != nil {
		return plan, fmt.Errorf("目录不可用（%s）", err.Error())
	}
	if !info.IsDir() {
		return plan, fmt.Errorf("路径不是文件夹")
	}
	maxBytes := maxImageMB * 1024 * 1024

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if walkErr != nil {
			if path == root {
				return walkErr
			}
			plan.complete = false
			if len(plan.errors) < 6 {
				rel, _ := filepath.Rel(root, path)
				plan.errors = append(plan.errors, fmt.Sprintf("无法访问 %s", filepath.ToSlash(rel)))
			}
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if path == root {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		parts := strings.Split(rel, "/")
		name := parts[len(parts)-1]

		if d.IsDir() {
			if skipDir(name) {
				return fs.SkipDir
			}
			if len(parts) == 1 {
				plan.seenFolders[name] = true
				if fi, e := d.Info(); e == nil {
					plan.folderTimes[name] = fi.ModTime().Unix()
				}
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 || skipFile(name) {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if !media.SupportedExts[ext] {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			if len(plan.errors) < 6 {
				plan.errors = append(plan.errors, fmt.Sprintf("无法读取 %s", rel))
			}
			return nil
		}
		if fi.Size() <= 0 {
			return nil
		}
		if fi.Size() > maxBytes {
			if len(plan.errors) < 6 {
				plan.errors = append(plan.errors, fmt.Sprintf("%s 超过单张 %d MB 上限，已跳过", rel, maxImageMB))
			}
			return nil
		}
		folder := ""
		if len(parts) > 1 {
			folder = parts[0]
		} else {
			plan.hasRootPhotos = true
		}
		plan.candidates = append(plan.candidates, scanCandidate{
			abs:         path,
			rel:         rel,
			albumFolder: folder,
			size:        fi.Size(),
			mtime:       fi.ModTime().UnixNano(),
			id:          store.PhotoID(lib.ID, rel),
		})
		return nil
	})
	if err != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			return plan, context.Canceled
		}
		return plan, err
	}
	return plan, nil
}

func skipDir(name string) bool {
	if name == "" || strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "@eaDir", "#recycle", "@Recently-Snapshot", "@__thumb", "$RECYCLE.BIN", "System Volume Information", "lost+found", "node_modules":
		return true
	}
	return false
}

func skipFile(name string) bool {
	if name == "" || strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") {
		return true
	}
	switch strings.ToLower(name) {
	case "thumbs.db", "desktop.ini":
		return true
	}
	return false
}

func fileExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir() && fi.Size() > 0
}
