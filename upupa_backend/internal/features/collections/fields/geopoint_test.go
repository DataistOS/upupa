// upupa_backend/internal/features/collections/fields/geopoint_test.go
package fields

import "testing"

func TestGeoPointFieldValidator_Validate(t *testing.T) {
	reqValidator := GeoPointFieldValidator{
		Field: SchemaField{Name: "location", Type: FieldTypeGeoPoint, Required: true},
	}
	if err := reqValidator.Validate(nil); err == nil {
		t.Fatal("expected error for required geopoint with nil value")
	}

	optValidator := GeoPointFieldValidator{
		Field: SchemaField{Name: "location", Type: FieldTypeGeoPoint, Required: false},
	}
	if err := optValidator.Validate(nil); err != nil {
		t.Fatalf("expected nil for optional geopoint with nil value, got %v", err)
	}

	if err := optValidator.Validate("52.52,13.405"); err == nil {
		t.Fatal("expected error for non-map geopoint value")
	}
	if err := optValidator.Validate(map[string]any{"lat": "52.52", "lng": 13.405}); err == nil {
		t.Fatal("expected error for non-float lat/lng")
	}
	if err := optValidator.Validate(map[string]any{"lat": 95.0, "lng": 13.405}); err == nil {
		t.Fatal("expected error for lat out of range [-90, 90]")
	}
	if err := optValidator.Validate(map[string]any{"lat": 52.52, "lng": -185.0}); err == nil {
		t.Fatal("expected error for lng out of range [-180, 180]")
	}

	if err := optValidator.Validate(map[string]any{"lat": 52.5200, "lng": 13.4050}); err != nil {
		t.Fatalf("expected valid geopoint to pass, got %v", err)
	}
}
