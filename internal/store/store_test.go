package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"mira/internal/model"
)

func newTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "data"), "我的照片", filepath.Join(dir, "photos"), 30)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	return st, dir
}

func place(key, name string) *model.Place {
	return &model.Place{Key: key, Name: name, Region: "r", Lat: 1, Lon: 2}
}

func TestOpenCreatesDefaultLibraryAndPersists(t *testing.T) {
	st, dir := newTestStore(t)
	libs := st.Libraries()
	if len(libs) != 1 || !libs[0].IsDefault || libs[0].Path != filepath.Join(dir, "photos") {
		t.Fatalf("unexpected default library: %+v", libs)
	}
	if got := st.Settings().WallIntervalSec; got != 120 {
		t.Fatalf("wall interval = %d, want 120 (30 must clamp to the 2-minute floor)", got)
	}
	if _, err := os.Stat(st.indexPath); err != nil {
		t.Fatalf("index.json not written: %v", err)
	}

	// Re-opening must not duplicate the default library.
	st2, err := Open(filepath.Join(dir, "data"), "我的照片", filepath.Join(dir, "photos"), 30)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if n := len(st2.Libraries()); n != 1 {
		t.Fatalf("libraries after reopen = %d, want 1", n)
	}
}

func TestIDsAreStableAndDistinct(t *testing.T) {
	a := PhotoID("lib_1", "旅行/a.jpg")
	b := PhotoID("lib_1", "旅行/a.jpg")
	c := PhotoID("lib_2", "旅行/a.jpg")
	d := PhotoID("lib_1", "旅行/b.jpg")
	if a != b {
		t.Fatalf("photo id not stable: %s vs %s", a, b)
	}
	if a == c || a == d {
		t.Fatalf("photo ids collided: %s %s %s", a, c, d)
	}
	if !strings.HasPrefix(a, "ph") || len(a) != 14 {
		t.Fatalf("unexpected photo id shape: %q", a)
	}
	al := AlbumID("lib_1", "旅行")
	if !strings.HasPrefix(al, "al") || len(al) != 12 || al != AlbumID("lib_1", "旅行") {
		t.Fatalf("unexpected album id: %q", al)
	}
}

func TestAlbumsDetailAndOrdering(t *testing.T) {
	st, _ := newTestStore(t)
	lib := st.Libraries()[0]
	st.EnsureAlbum(lib.ID, "旧相册", "旧相册", 100)
	st.EnsureAlbum(lib.ID, "新相册", "新相册", 200)
	// Empty folders are still albums.
	if got := len(st.Albums()); got != 2 {
		t.Fatalf("albums = %d, want 2", got)
	}
	oldID := AlbumID(lib.ID, "旧相册")
	newID := AlbumID(lib.ID, "新相册")
	for i, taken := range []int64{1600000000, 1640000000, 1700000000} {
		st.UpsertPhoto(model.Photo{
			ID: PhotoID(lib.ID, "旧相册/"+string(rune('a'+i))), LibraryID: lib.ID, RelPath: "旧相册/x",
			AlbumID: oldID, FileName: "x", Title: "t", TakenAt: taken, Width: 4, Height: 3, Aspect: 1.33,
			IndexedAt: 500,
		})
	}
	st.UpsertPhoto(model.Photo{
		ID: PhotoID(lib.ID, "新相册/only"), LibraryID: lib.ID, RelPath: "新相册/only.jpg",
		AlbumID: newID, FileName: "only.jpg", Title: "only", TakenAt: 1650000000, Width: 4, Height: 3, IndexedAt: 900,
	})

	albums := st.Albums()
	if len(albums) != 2 {
		t.Fatalf("albums = %d", len(albums))
	}
	if albums[0].ID != newID {
		t.Fatalf("expected most recently indexed album first, got %s", albums[0].Name)
	}
	detail, err := st.AlbumDetail(oldID)
	if err != nil {
		t.Fatalf("album detail: %v", err)
	}
	if detail.Album.Count != 3 || len(detail.Album.Covers) != 3 || detail.Album.Cover == nil {
		t.Fatalf("unexpected detail counts: %+v", detail.Album)
	}
	if detail.Album.YearMin != 2020 || detail.Album.YearMax != 2023 {
		t.Fatalf("year range = %d-%d", detail.Album.YearMin, detail.Album.YearMax)
	}
	if detail.Photos[0].TakenAt != 1700000000 {
		t.Fatalf("photos not sorted newest first: %d", detail.Photos[0].TakenAt)
	}
	if _, err := st.AlbumDetail("al_missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestTimelineGroupsByLocalYearAndMonth(t *testing.T) {
	st, _ := newTestStore(t)
	lib := st.Libraries()[0]
	album := st.EnsureAlbum(lib.ID, "A", "A", 1)
	base := func(y int, m time.Month, d int) int64 {
		return time.Date(y, m, d, 12, 0, 0, 0, time.Local).Unix()
	}
	times := []int64{
		base(2024, time.November, 2),
		base(2024, time.November, 20),
		base(2024, time.March, 5),
		base(2023, time.June, 9),
	}
	for i, ts := range times {
		id := PhotoID(lib.ID, "A/"+string(rune('a'+i)))
		st.UpsertPhoto(model.Photo{ID: id, LibraryID: lib.ID, AlbumID: album.ID, FileName: string(rune('a' + i)), TakenAt: ts, IndexedAt: ts})
	}
	tl := st.Timeline()
	if tl.Total != 4 || len(tl.Years) != 2 {
		t.Fatalf("unexpected timeline: total=%d years=%d", tl.Total, len(tl.Years))
	}
	if tl.Years[0].Year != 2024 || tl.Years[0].Count != 3 || len(tl.Years[0].Months) != 2 {
		t.Fatalf("unexpected first year: %+v", tl.Years[0])
	}
	if tl.Years[0].Months[0].Month != 11 || tl.Years[0].Months[0].Count != 2 || tl.Years[0].Months[1].Month != 3 {
		t.Fatalf("months not ordered newest first: %+v", tl.Years[0].Months)
	}
	if tl.Years[1].Year != 2023 || tl.Years[1].Months[0].Key != "2023-06" {
		t.Fatalf("unexpected second year: %+v", tl.Years[1])
	}
}

func TestLocationsIncludeUnknownAndDetail(t *testing.T) {
	st, _ := newTestStore(t)
	lib := st.Libraries()[0]
	album := st.EnsureAlbum(lib.ID, "A", "A", 1)
	seq := 0
	add := func(key string, taken int64) {
		seq++
		p := model.Photo{
			ID: PhotoID(lib.ID, fmt.Sprintf("A/%s-%d", key, seq)), LibraryID: lib.ID, AlbumID: album.ID,
			FileName: "f", TakenAt: taken, IndexedAt: taken,
		}
		if key != "" {
			p.Place = place(key, "京都")
		}
		st.UpsertPhoto(p)
	}
	add("city:kyoto", 100)
	add("city:kyoto", 200)
	add("city:shanghai", 300)
	add("", 400) // no GPS → unknown bucket
	add("", 500)

	locs := st.Locations()
	if len(locs) != 3 {
		t.Fatalf("locations = %d, want 3: %+v", len(locs), locs)
	}
	if locs[0].Key != "city:kyoto" || locs[0].Count != 2 {
		t.Fatalf("expected kyoto first with 2 photos, got %+v", locs[0])
	}
	foundUnknown := false
	for _, l := range locs {
		if l.Key == "unknown" && l.Name == "未记录地点" && l.Count == 2 {
			foundUnknown = true
		}
	}
	if !foundUnknown {
		t.Fatalf("unknown bucket missing: %+v", locs)
	}
	detail, err := st.LocationDetail("city:kyoto")
	if err != nil {
		t.Fatalf("location detail: %v", err)
	}
	if detail.Count != 2 || len(detail.Photos) != 2 || detail.Cover == nil || detail.Photos[0].TakenAt != 200 {
		t.Fatalf("unexpected location detail: %+v", detail)
	}
	unk, err := st.LocationDetail("unknown")
	if err != nil || unk.Count != 2 || unk.Name != "未记录地点" {
		t.Fatalf("unknown detail: %+v err=%v", unk, err)
	}
	if _, err := st.LocationDetail("city:nowhere"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	photos, albums, locations, years := st.Counts()
	if photos != 5 || albums != 1 || locations != 3 || years != 1 {
		t.Fatalf("counts = %d %d %d %d", photos, albums, locations, years)
	}
}

func TestWallBatchIsDiverseUniqueAndExcludes(t *testing.T) {
	st, _ := newTestStore(t)
	lib := st.Libraries()[0]
	var all []string
	for a := 0; a < 6; a++ {
		name := "相册" + string(rune('A'+a))
		album := st.EnsureAlbum(lib.ID, name, name, 1)
		for i := 0; i < 5; i++ {
			id := PhotoID(lib.ID, name+"/"+string(rune('a'+i)))
			st.UpsertPhoto(model.Photo{ID: id, LibraryID: lib.ID, AlbumID: album.ID, FileName: name, IndexedAt: int64(i)})
			all = append(all, id)
		}
	}
	batch := st.WallBatch(8, nil)
	if len(batch) != 8 {
		t.Fatalf("batch size = %d, want 8", len(batch))
	}
	seen := map[string]bool{}
	perAlbum := map[string]int{}
	for _, c := range batch {
		if seen[c.ID] {
			t.Fatalf("duplicate photo in batch: %s", c.ID)
		}
		seen[c.ID] = true
		perAlbum[c.AlbumID]++
		if perAlbum[c.AlbumID] > 2 {
			t.Fatalf("album cap exceeded: %+v", perAlbum)
		}
	}
	// With 30 photos across 6 albums, excluding the current 8 still yields a
	// full batch made only of photos that are not on screen right now.
	excluded := map[string]bool{}
	for _, id := range all[:8] {
		excluded[id] = true
	}
	next := st.WallBatch(8, all[:8])
	if len(next) != 8 {
		t.Fatalf("excluded batch size = %d, want 8", len(next))
	}
	for _, c := range next {
		if excluded[c.ID] {
			t.Fatalf("excluded photo returned too early: %s", c.ID)
		}
	}
	if got := st.WallBatch(24, nil); len(got) != 24 {
		t.Fatalf("large batch = %d, want 24", len(got))
	}
	if got := st.WallBatch(0, nil); len(got) != 8 {
		t.Fatalf("default batch = %d, want 8", len(got))
	}
	// The wall never needs more than 24 tiles; larger requests are clamped.
	if got := st.WallBatch(999, nil); len(got) != 24 {
		t.Fatalf("oversized batch = %d, want 24", len(got))
	}
}

func TestRemoveLibraryClearsIndexAndReassignsDefault(t *testing.T) {
	st, _ := newTestStore(t)
	first := st.Libraries()[0]
	second := model.Library{ID: NewLibraryID(), Name: "备份", Path: "/photos2"}
	if err := st.AddLibrary(second); err != nil {
		t.Fatalf("add library: %v", err)
	}
	if err := st.AddLibrary(second); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate path should conflict, got %v", err)
	}
	a1 := st.EnsureAlbum(first.ID, "A", "A", 1)
	a2 := st.EnsureAlbum(second.ID, "B", "B", 1)
	st.UpsertPhoto(model.Photo{ID: "ph1", LibraryID: first.ID, AlbumID: a1.ID})
	st.UpsertPhoto(model.Photo{ID: "ph2", LibraryID: second.ID, AlbumID: a2.ID})

	removed, err := st.RemoveLibrary(first.ID)
	if err != nil || len(removed) != 1 || removed[0] != "ph1" {
		t.Fatalf("remove library: removed=%v err=%v", removed, err)
	}
	if _, ok := st.Photo("ph1"); ok {
		t.Fatal("photo of removed library still indexed")
	}
	if _, ok := st.GetAlbum(a1.ID); ok {
		t.Fatal("album of removed library still indexed")
	}
	if _, ok := st.Photo("ph2"); !ok {
		t.Fatal("photo of remaining library was removed")
	}
	libs := st.Libraries()
	if len(libs) != 1 || libs[0].ID != second.ID || !libs[0].IsDefault {
		t.Fatalf("remaining library should become default: %+v", libs)
	}
	if _, err := st.RemoveLibrary("lib_missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if photos, albums := st.Totals(); photos != 1 || albums != 1 {
		t.Fatalf("totals = %d/%d, want 1/1", photos, albums)
	}
}

func TestSetSettingsClampsInterval(t *testing.T) {
	st, _ := newTestStore(t)
	for _, c := range []struct{ in, want int }{
		{5, 120}, {119, 120}, {120, 120}, {300, 300}, {3600, 3600}, {99999, 3600},
	} {
		if err := st.SetSettings(model.Settings{WallIntervalSec: c.in}); err != nil {
			t.Fatalf("set settings %d: %v", c.in, err)
		}
		if got := st.Settings().WallIntervalSec; got != c.want {
			t.Errorf("SetSettings(%d) -> %d, want %d", c.in, got, c.want)
		}
	}
}

func TestRenameAlbumRebuildsIDsAndMovesCaches(t *testing.T) {
	st, dir := newTestStore(t)
	lib := st.Libraries()[0]
	old := st.EnsureAlbum(lib.ID, "旧名", "旧名", 100)
	other := st.EnsureAlbum(lib.ID, "别的", "别的", 100)
	loose := st.EnsureAlbum(lib.ID, "", "散片", 0)

	p1 := PhotoID(lib.ID, "旧名/a.jpg")
	p2 := PhotoID(lib.ID, "旧名/子目录/b.jpg")
	p3 := PhotoID(lib.ID, "别的/c.jpg")
	st.UpsertPhoto(model.Photo{ID: p1, LibraryID: lib.ID, RelPath: "旧名/a.jpg", AlbumID: old.ID, FileName: "a.jpg", TakenAt: 2, IndexedAt: 10})
	st.UpsertPhoto(model.Photo{ID: p2, LibraryID: lib.ID, RelPath: "旧名/子目录/b.jpg", AlbumID: old.ID, FileName: "b.jpg", TakenAt: 1, IndexedAt: 10})
	st.UpsertPhoto(model.Photo{ID: p3, LibraryID: lib.ID, RelPath: "别的/c.jpg", AlbumID: other.ID, FileName: "c.jpg", TakenAt: 3, IndexedAt: 10})
	for _, id := range []string{p1, p2, p3} {
		for _, path := range []string{st.ThumbPath(id), st.PreviewPath(id)} {
			if err := os.WriteFile(path, []byte("jpg"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}

	if _, err := st.RenameAlbum(loose.ID, "新名字"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("loose album rename should be invalid, got %v", err)
	}
	if _, err := st.RenameAlbum(old.ID, "别的"); !errors.Is(err, ErrConflict) {
		t.Fatalf("rename onto an existing album should conflict, got %v", err)
	}
	if _, err := st.RenameAlbum("al_missing", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	view, err := st.RenameAlbum(old.ID, "新名")
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	newAlbumID := AlbumID(lib.ID, "新名")
	if view.ID != newAlbumID || view.Name != "新名" || view.Count != 2 || view.Cover == nil || !view.Renamable {
		t.Fatalf("unexpected view after rename: %+v", view)
	}
	for _, a := range st.Albums() {
		if a.ID == loose.ID && a.Renamable {
			t.Fatalf("loose album must not be renamable: %+v", a)
		}
		if a.ID == other.ID && !a.Renamable {
			t.Fatalf("folder album should be renamable: %+v", a)
		}
	}
	if _, ok := st.GetAlbum(old.ID); ok {
		t.Fatal("old album id still present")
	}
	np1 := PhotoID(lib.ID, "新名/a.jpg")
	np2 := PhotoID(lib.ID, "新名/子目录/b.jpg")
	for _, id := range []string{np1, np2} {
		p, ok := st.Photo(id)
		if !ok || p.AlbumID != newAlbumID {
			t.Fatalf("photo %s not re-keyed: %+v ok=%v", id, p, ok)
		}
		if _, err := os.Stat(st.ThumbPath(id)); err != nil {
			t.Fatalf("thumb not moved for %s: %v", id, err)
		}
		if _, err := os.Stat(st.PreviewPath(id)); err != nil {
			t.Fatalf("preview not moved for %s: %v", id, err)
		}
	}
	if p, ok := st.Photo(np2); !ok || p.RelPath != "新名/子目录/b.jpg" || p.FileName != "b.jpg" {
		t.Fatalf("nested path not rewritten: %+v", p)
	}
	if _, ok := st.Photo(p1); ok {
		t.Fatal("old photo id still indexed")
	}
	if _, err := os.Stat(st.ThumbPath(p1)); !os.IsNotExist(err) {
		t.Fatalf("old thumb left behind: %v", err)
	}
	if p, ok := st.Photo(p3); !ok || p.AlbumID != other.ID {
		t.Fatal("unrelated photo changed")
	}

	// The rename must survive a restart.
	st2, err := Open(filepath.Join(dir, "data"), "我的照片", filepath.Join(dir, "photos"), 120)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	detail, err := st2.AlbumDetail(newAlbumID)
	if err != nil || detail.Album.Name != "新名" || len(detail.Photos) != 2 {
		t.Fatalf("renamed album not persisted: %+v err=%v", detail.Album, err)
	}
	if _, ok := st2.GetAlbum(old.ID); ok {
		t.Fatal("old album id persisted")
	}
}

func TestDeleteAlbumDropsAlbumAndItsPhotos(t *testing.T) {
	st, dir := newTestStore(t)
	lib := st.Libraries()[0]
	victim := st.EnsureAlbum(lib.ID, "要删的", "要删的", 100)
	other := st.EnsureAlbum(lib.ID, "留下的", "留下的", 100)
	loose := st.EnsureAlbum(lib.ID, "", "散片", 0)

	p1 := PhotoID(lib.ID, "要删的/a.jpg")
	p2 := PhotoID(lib.ID, "要删的/子目录/b.jpg")
	p3 := PhotoID(lib.ID, "留下的/c.jpg")
	p4 := PhotoID(lib.ID, "d.jpg")
	st.UpsertPhoto(model.Photo{ID: p1, LibraryID: lib.ID, RelPath: "要删的/a.jpg", AlbumID: victim.ID, FileName: "a.jpg", TakenAt: 2, IndexedAt: 10})
	st.UpsertPhoto(model.Photo{ID: p2, LibraryID: lib.ID, RelPath: "要删的/子目录/b.jpg", AlbumID: victim.ID, FileName: "b.jpg", TakenAt: 1, IndexedAt: 10})
	st.UpsertPhoto(model.Photo{ID: p3, LibraryID: lib.ID, RelPath: "留下的/c.jpg", AlbumID: other.ID, FileName: "c.jpg", TakenAt: 3, IndexedAt: 10})
	st.UpsertPhoto(model.Photo{ID: p4, LibraryID: lib.ID, RelPath: "d.jpg", AlbumID: loose.ID, FileName: "d.jpg", TakenAt: 4, IndexedAt: 10})
	for _, id := range []string{p1, p2, p3, p4} {
		for _, path := range []string{st.ThumbPath(id), st.PreviewPath(id)} {
			if err := os.WriteFile(path, []byte("jpg"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}

	if _, err := st.DeleteAlbum(loose.ID); !errors.Is(err, ErrInvalid) {
		t.Fatalf("loose bucket delete should be invalid, got %v", err)
	}
	if _, err := st.DeleteAlbum("al_missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if _, ok := st.GetAlbum(victim.ID); !ok {
		t.Fatal("failed delete must leave the album in place")
	}

	removed, err := st.DeleteAlbum(victim.ID)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	want := []string{p1, p2}
	sort.Strings(want)
	if len(removed) != len(want) || removed[0] != want[0] || removed[1] != want[1] {
		t.Fatalf("removed photos = %v, want %v", removed, want)
	}
	if _, ok := st.GetAlbum(victim.ID); ok {
		t.Fatal("deleted album still present")
	}
	if _, err := st.AlbumDetail(victim.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("album detail after delete: %v", err)
	}
	for _, id := range []string{p1, p2} {
		if _, ok := st.Photo(id); ok {
			t.Fatalf("photo %s of the deleted album still indexed", id)
		}
	}
	// Store.DeleteAlbum itself never touches caches: the manager removes them
	// after the index is safely saved.
	for _, id := range []string{p1, p2} {
		if _, err := os.Stat(st.ThumbPath(id)); err != nil {
			t.Fatalf("store layer should leave cache cleanup to the caller: %v", err)
		}
	}
	if p, ok := st.Photo(p3); !ok || p.AlbumID != other.ID {
		t.Fatal("photo of another album changed")
	}
	if p, ok := st.Photo(p4); !ok || p.AlbumID != loose.ID {
		t.Fatal("loose photo changed")
	}
	if _, ok := st.GetAlbum(other.ID); !ok {
		t.Fatal("other album vanished")
	}
	if _, ok := st.GetAlbum(loose.ID); !ok {
		t.Fatal("loose bucket vanished")
	}

	// The delete must survive a restart.
	st2, err := Open(filepath.Join(dir, "data"), "我的照片", filepath.Join(dir, "photos"), 120)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if _, ok := st2.GetAlbum(victim.ID); ok {
		t.Fatal("deleted album persisted after reopen")
	}
	for _, id := range []string{p1, p2} {
		if _, ok := st2.Photo(id); ok {
			t.Fatalf("deleted photo %s persisted after reopen", id)
		}
	}
	if _, ok := st2.Photo(p3); !ok {
		t.Fatal("unrelated photo lost after reopen")
	}
}

func TestIsPathInside(t *testing.T) {
	cases := []struct {
		root, target string
		want         bool
	}{
		{"/photos", "/photos", true},
		{"/photos", "/photos/a/b.jpg", true},
		{"/photos", "/photos2/a.jpg", false},
		{"/photos", "/photos/../etc/passwd", false},
		{"/photos/", "/photos/x", true},
	}
	for _, c := range cases {
		if got := IsPathInside(c.root, c.target); got != c.want {
			t.Errorf("IsPathInside(%q,%q) = %v, want %v", c.root, c.target, got, c.want)
		}
	}
}

func TestSaveLeavesNoTempFiles(t *testing.T) {
	st, _ := newTestStore(t)
	st.EnsureAlbum(st.Libraries()[0].ID, "A", "A", 1)
	if err := st.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	entries, err := os.ReadDir(filepath.Dir(st.indexPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".index-") {
			t.Fatalf("leftover temp index file: %s", e.Name())
		}
	}
}
