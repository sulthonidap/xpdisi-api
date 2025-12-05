package helper

import (
	"math"
	"strconv"
)

// CalculateDistanceHaversine menghitung jarak antara 2 koordinat menggunakan formula Haversine
// Mengembalikan jarak dalam kilometer (km)
// Formula: d = 2 * R * arcsin(√(sin²(Δlat/2) + cos(lat1) * cos(lat2) * sin²(Δlon/2)))
// R = radius bumi = 6371 km
func CalculateDistanceHaversine(lat1, lon1, lat2, lon2 float64) float64 {
	// Konversi derajat ke radian
	const R = 6371.0 // Radius bumi dalam kilometer

	// Konversi latitude dan longitude dari derajat ke radian
	lat1Rad := lat1 * math.Pi / 180
	lon1Rad := lon1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	lon2Rad := lon2 * math.Pi / 180

	// Selisih latitude dan longitude
	dLat := lat2Rad - lat1Rad
	dLon := lon2Rad - lon1Rad

	// Formula Haversine
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	// Jarak dalam kilometer
	distance := R * c

	return distance
}

// ParseCoordinateString mengkonversi string koordinat ke float64
// Mengembalikan error jika parsing gagal
func ParseCoordinateString(coord string) (float64, error) {
	if coord == "" {
		return 0, nil
	}
	return strconv.ParseFloat(coord, 64)
}

// ValidateLocationDistance memvalidasi apakah lokasi user berada dalam radius yang diizinkan
// Mengembalikan (jarak dalam km, apakah valid, error)
func ValidateLocationDistance(userLatStr, userLonStr, mitraLatStr, mitraLonStr string, maxDistanceKm float64) (float64, bool, error) {
	// Parse koordinat user
	userLat, err := ParseCoordinateString(userLatStr)
	if err != nil {
		return 0, false, err
	}
	userLon, err := ParseCoordinateString(userLonStr)
	if err != nil {
		return 0, false, err
	}

	// Parse koordinat mitra
	mitraLat, err := ParseCoordinateString(mitraLatStr)
	if err != nil {
		return 0, false, err
	}
	mitraLon, err := ParseCoordinateString(mitraLonStr)
	if err != nil {
		return 0, false, err
	}

	// Validasi koordinat tidak kosong
	if userLat == 0 && userLon == 0 {
		return 0, false, nil
	}
	if mitraLat == 0 && mitraLon == 0 {
		return 0, false, nil
	}

	// Hitung jarak
	distance := CalculateDistanceHaversine(userLat, userLon, mitraLat, mitraLon)

	// Validasi jarak (jika maxDistanceKm = 0, berarti tidak ada batasan)
	if maxDistanceKm > 0 && distance > maxDistanceKm {
		return distance, false, nil
	}

	return distance, true, nil
}

