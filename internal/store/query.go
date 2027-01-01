package store

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"time"

	"mira/internal/media"
	"mira/internal/model"
)

func photoCard(p model.Photo, albumName string) model.PhotoCard {
	loc := ""
	if p.Place != nil {
		loc = p.Place.Name
	}
	return model.PhotoCard{
		ID:           p.ID,
		AlbumID:      p.AlbumID,
		AlbumName:    albumName,
		Title:        p.Title,
		Width:        p.Width,
		Height:       p.Height,
		Aspect:       p.Aspect,
		Color:        p.Color,
		TakenAt:      p.TakenAt,
		TakenSource:  p.TakenSource,
		LocationName: loc,
		Camera:       media.CameraName(p.CameraMake, p.CameraModel),
	}
}

func sortPhotosDesc(ps []model.Photo) {
	sort.SliceStable(ps, func(i, j int) bool {
		if ps[i].TakenAt != ps[j].TakenAt {
			return ps[i].TakenAt > ps[j].TakenAt
		}
		if ps[i].FileName != ps[j].FileName {
			return ps[i].FileName < ps[j].FileName
		}
		return ps[i].ID < ps[j].ID
	})
}

func (s *Store) albumViewLocked(rec model.AlbumRecord, ps []model.Photo, libNames map[string]string) model.AlbumView {
	sortPhotosDesc(ps)
	v := model.AlbumView{
		ID:          rec.ID,
		LibraryID:   rec.LibraryID,
		LibraryName: libNames[rec.LibraryID],
		Name:        rec.Name,
		Renamable:   rec.Folder != "",
		Count:       len(ps),
		Covers:      []model.PhotoCard{},
		CreatedAt:   rec.CreatedAt,
		UpdatedAt:   rec.CreatedAt,
	}
	for i, p := range ps {
		card := photoCard(p, rec.Name)
		if i == 0 {
			c := card
			v.Cover = &c
		}
		if i < 4 {
			v.Covers = append(v.Covers, card)
		}
		if p.IndexedAt > v.UpdatedAt {
			v.UpdatedAt = p.IndexedAt
		}
		if p.TakenAt > 0 {
			y := time.Unix(p.TakenAt, 0).In(time.Local).Year()
			if v.YearMin == 0 || y < v.YearMin {
				v.YearMin = y
			}
			if y > v.YearMax {
				v.YearMax = y
			}
		}
	}
	return v
}

func (s *Store) libraryNamesLocked() map[string]string {
	names := make(map[string]string, len(s.state.Libraries))
	for _, l := range s.state.Libraries {
		names[l.ID] = l.Name
	}
	return names
}

// Albums returns all albums (including empty ones) sorted by recent activity.
func (s *Store) Albums() []model.AlbumView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.albumsLocked()
}

func (s *Store) albumsLocked() []model.AlbumView {
	names := s.libraryNamesLocked()
	byAlbum := make(map[string][]model.Photo, len(s.state.Albums))
	for _, p := range s.state.Photos {
		byAlbum[p.AlbumID] = append(byAlbum[p.AlbumID], p)
	}
	out := make([]model.AlbumView, 0, len(s.state.Albums))
	for _, rec := range s.state.Albums {
		out = append(out, s.albumViewLocked(rec, byAlbum[rec.ID], names))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (s *Store) AlbumDetail(id string) (model.AlbumDetail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.state.Albums[id]
	if !ok {
		return model.AlbumDetail{}, ErrNotFound
	}
	ps := make([]model.Photo, 0, 32)
	for _, p := range s.state.Photos {
		if p.AlbumID == id {
			ps = append(ps, p)
		}
	}
	sortPhotosDesc(ps)
	view := s.albumViewLocked(rec, ps, s.libraryNamesLocked())
	cards := make([]model.PhotoCard, 0, len(ps))
	for _, p := range ps {
		cards = append(cards, photoCard(p, rec.Name))
	}
	return model.AlbumDetail{Album: view, Photos: cards}, nil
}

// Timeline groups photos by year and month, newest first.
func (s *Store) Timeline() model.TimelineView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	type ym struct {
		year  int
		month int
	}
	groups := make(map[ym][]model.PhotoCard)
	yearCount := make(map[int]int)
	total := 0
	for _, p := range s.state.Photos {
		t := time.Unix(p.TakenAt, 0).In(time.Local)
		key := ym{t.Year(), int(t.Month())}
		albumName := ""
		if a, ok := s.state.Albums[p.AlbumID]; ok {
			albumName = a.Name
		}
		groups[key] = append(groups[key], photoCard(p, albumName))
		yearCount[key.year]++
		total++
	}
	years := make([]int, 0, len(yearCount))
	for y := range yearCount {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	out := model.TimelineView{Years: make([]model.YearGroup, 0, len(years)), Total: total}
	for _, y := range years {
		yg := model.YearGroup{Year: y, Count: yearCount[y], Months: []model.MonthGroup{}}
		for m := 12; m >= 1; m-- {
			cards := groups[ym{y, m}]
			if len(cards) == 0 {
				continue
			}
			sort.SliceStable(cards, func(i, j int) bool {
				if cards[i].TakenAt != cards[j].TakenAt {
					return cards[i].TakenAt > cards[j].TakenAt
				}
				return cards[i].ID < cards[j].ID
			})
			yg.Months = append(yg.Months, model.MonthGroup{
				Key:    fmt.Sprintf("%04d-%02d", y, m),
				Month:  m,
				Count:  len(cards),
				Photos: cards,
			})
		}
		out.Years = append(out.Years, yg)
	}
	return out
}

// Locations groups photos by resolved place, most populated first.
func (s *Store) Locations() []model.LocationView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.locationsLocked()
}

func (s *Store) locationsLocked() []model.LocationView {
	type agg struct {
		view   model.LocationView
		photos []model.Photo
	}
	groups := make(map[string]*agg)
	for _, p := range s.state.Photos {
		place := p.Place
		if place == nil {
			place = media.UnknownLocation()
		}
		g, ok := groups[place.Key]
		if !ok {
			g = &agg{view: model.LocationView{
				Key: place.Key, Name: place.Name, Region: place.Region, Lat: place.Lat, Lon: place.Lon,
			}}
			groups[place.Key] = g
		}
		g.photos = append(g.photos, p)
	}
	out := make([]model.LocationView, 0, len(groups))
	for _, g := range groups {
		sortPhotosDesc(g.photos)
		v := g.view
		v.Count = len(g.photos)
		albumName := ""
		if a, ok := s.state.Albums[g.photos[0].AlbumID]; ok {
			albumName = a.Name
		}
		c := photoCard(g.photos[0], albumName)
		v.Cover = &c
		v.LastAt = g.photos[0].TakenAt
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (s *Store) LocationDetail(key string) (model.LocationDetail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if key == "" {
		key = "unknown"
	}
	place := media.UnknownLocation()
	ps := make([]model.Photo, 0, 32)
	for _, p := range s.state.Photos {
		pk := "unknown"
		if p.Place != nil {
			pk = p.Place.Key
		}
		if pk != key {
			continue
		}
		if p.Place != nil {
			place = p.Place
		}
		ps = append(ps, p)
	}
	if len(ps) == 0 {
		return model.LocationDetail{}, ErrNotFound
	}
	sortPhotosDesc(ps)
	detail := model.LocationDetail{
		LocationView: model.LocationView{
			Key: place.Key, Name: place.Name, Region: place.Region, Lat: place.Lat, Lon: place.Lon, Count: len(ps),
		},
		Photos: make([]model.PhotoCard, 0, len(ps)),
	}
	for _, p := range ps {
		albumName := ""
		if a, ok := s.state.Albums[p.AlbumID]; ok {
			albumName = a.Name
		}
		detail.Photos = append(detail.Photos, photoCard(p, albumName))
	}
	first := detail.Photos[0]
	detail.Cover = &first
	detail.LastAt = ps[0].TakenAt
	return detail, nil
}

func (s *Store) PhotoDetail(id string) (model.PhotoDetail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.state.Photos[id]
	if !ok {
		return model.PhotoDetail{}, ErrNotFound
	}
	albumName := ""
	if a, ok := s.state.Albums[p.AlbumID]; ok {
		albumName = a.Name
	}
	libName := ""
	for _, l := range s.state.Libraries {
		if l.ID == p.LibraryID {
			libName = l.Name
			break
		}
	}
	d := model.PhotoDetail{
		PhotoCard:   photoCard(p, albumName),
		LibraryID:   p.LibraryID,
		LibraryName: libName,
		FileName:    p.FileName,
		CameraMake:  p.CameraMake,
		CameraModel: p.CameraModel,
		Lens:        p.Lens,
		Aperture:    p.Aperture,
		Shutter:     p.Shutter,
		ISO:         p.ISO,
		FocalLength: p.FocalLength,
		Lat:         p.Lat,
		Lon:         p.Lon,
		Altitude:    p.Altitude,
		FileSize:    p.Size,
		IndexedAt:   p.IndexedAt,
	}
	if p.Place != nil {
		pl := *p.Place
		d.Place = &pl
	}
	return d, nil
}

// WallBatch picks a random, album-diverse batch of photos. Every image is
// served from the SSD cache, so rotating the wall never wakes the HDD.
func (s *Store) WallBatch(n int, excludeIDs []string) []model.PhotoCard {
	if n <= 0 {
		n = 8
	}
	if n > 24 {
		n = 24
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.state.Photos) == 0 {
		return []model.PhotoCard{}
	}
	excluded := make(map[string]bool, len(excludeIDs))
	for _, id := range excludeIDs {
		excluded[id] = true
	}
	preferred := make([]model.PhotoCard, 0, len(s.state.Photos))
	fallback := make([]model.PhotoCard, 0, len(excludeIDs))
	for _, p := range s.state.Photos {
		albumName := ""
		if a, ok := s.state.Albums[p.AlbumID]; ok {
			albumName = a.Name
		}
		c := photoCard(p, albumName)
		if excluded[p.ID] {
			fallback = append(fallback, c)
		} else {
			preferred = append(preferred, c)
		}
	}
	rand.Shuffle(len(preferred), func(i, j int) { preferred[i], preferred[j] = preferred[j], preferred[i] })
	rand.Shuffle(len(fallback), func(i, j int) { fallback[i], fallback[j] = fallback[j], fallback[i] })
	picked := make([]model.PhotoCard, 0, n)
	used := make(map[string]bool, n)
	albumCount := make(map[string]int)
	add := func(list []model.PhotoCard, capPerAlbum int) {
		for _, c := range list {
			if len(picked) >= n {
				return
			}
			if used[c.ID] {
				continue
			}
			if capPerAlbum > 0 && albumCount[c.AlbumID] >= capPerAlbum {
				continue
			}
			used[c.ID] = true
			albumCount[c.AlbumID]++
			picked = append(picked, c)
		}
	}
	// First pass: at most two photos per album for a varied mosaic.
	add(preferred, 2)
	if len(picked) < n {
		add(fallback, 2)
	}
	// Second pass: relax the album cap if the library is small.
	if len(picked) < n {
		add(preferred, 0)
	}
	if len(picked) < n {
		add(fallback, 0)
	}
	rand.Shuffle(len(picked), func(i, j int) { picked[i], picked[j] = picked[j], picked[i] })
	return picked
}

func (s *Store) Counts() (photos, albums, locations, years int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	photos = len(s.state.Photos)
	albums = len(s.state.Albums)
	locSet := make(map[string]bool)
	yearSet := make(map[int]bool)
	for _, p := range s.state.Photos {
		if p.Place != nil {
			locSet[p.Place.Key] = true
		} else {
			locSet["unknown"] = true
		}
		yearSet[time.Unix(p.TakenAt, 0).In(time.Local).Year()] = true
	}
	return photos, albums, len(locSet), len(yearSet)
}

func (s *Store) CacheStats() model.CacheStats {
	var st model.CacheStats
	sumDir := func(dir string) int64 {
		var total int64
		_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if info, err := d.Info(); err == nil {
				total += info.Size()
				st.Files++
			}
			return nil
		})
		return total
	}
	st.ThumbBytes = sumDir(s.thumbDir)
	st.PreviewBytes = sumDir(s.previewDir)
	st.TotalBytes = st.ThumbBytes + st.PreviewBytes
	if info, err := os.Stat(s.indexPath); err == nil {
		st.IndexBytes = info.Size()
	}
	return st
}

// Totals returns the number of indexed photos and albums without aggregating
// places or years; used by the lightweight health endpoint.
func (s *Store) Totals() (photos, albums int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.state.Photos), len(s.state.Albums)
}
