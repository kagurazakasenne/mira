package media

import "testing"

func TestResolvePlaceNearCity(t *testing.T) {
	// Arashiyama is ~10 km from central Kyoto and must fold into the Kyoto group.
	p := ResolvePlace(35.0094, 135.6668)
	if p == nil {
		t.Fatal("expected a place")
	}
	if p.Key != "city:kyoto" || p.Name != "京都" || p.Region != "日本 · 京都府" {
		t.Fatalf("unexpected place: %+v", p)
	}
	if p.Lat != 35.0116 || p.Lon != 135.7681 {
		t.Fatalf("expected canonical city coordinates, got %v,%v", p.Lat, p.Lon)
	}
}

func TestResolvePlaceFallsBackToBucket(t *testing.T) {
	// Akureyri is ~250 km from Reykjavik: too far for the city radius.
	p := ResolvePlace(65.6835, -18.1262)
	if p == nil {
		t.Fatal("expected a place")
	}
	if p.Key != "gps:65.5,-18.0" {
		t.Fatalf("unexpected bucket key: %q", p.Key)
	}
	if p.Name != "65.5°N, 18.0°W" || p.Region != "GPS 坐标" {
		t.Fatalf("unexpected bucket name/region: %+v", p)
	}
	// Points in the same 0.5° cell share a bucket; a nearby point outside it does not.
	same := ResolvePlace(65.6, -18.2)
	if same.Key != p.Key {
		t.Fatalf("expected same bucket, got %q vs %q", same.Key, p.Key)
	}
	other := ResolvePlace(10.0, 150.0)
	if other.Key == p.Key || other.Region != "GPS 坐标" {
		t.Fatalf("expected a distinct ocean bucket, got %+v", other)
	}
}

func TestResolvePlaceSouthernHemisphere(t *testing.T) {
	p := ResolvePlace(-33.86, 151.21)
	if p == nil || p.Key != "city:sydney" || p.Name != "悉尼" {
		t.Fatalf("expected Sydney, got %+v", p)
	}
	bucket := ResolvePlace(-40.2, -100.4)
	if bucket.Key != "gps:-40.0,-100.5" || bucket.Name != "40.0°S, 100.5°W" {
		t.Fatalf("unexpected southern bucket: %+v", bucket)
	}
}

func TestUnknownLocation(t *testing.T) {
	p := UnknownLocation()
	if p.Key != "unknown" || p.Name != "未记录地点" {
		t.Fatalf("unexpected unknown place: %+v", p)
	}
}
