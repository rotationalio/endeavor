package enum

//go:generate enumify -names InterpolationFilterNames

type InterpolationFilter uint8

const (
	InterpolationFilterUnknown InterpolationFilter = iota
	InterpolationFilterNearestNeighbor
	InterpolationFilterBiLinear
	InterpolationFilterApproxBiLinear
	InterpolationFilterCatmullRom
)

var InterpolationFilterNames = []string{
	"unknown",
	"nearest_neighbor",
	"bilinear",
	"approx_bilinear",
	"catmull_rom",
}
