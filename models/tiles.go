package models

type TilesComponent struct {
	Keyword            string `json:"keyword"`
	LocationSlug       string `json:"location_slug"`
	TilesPerPage       int    `json:"tiles_per_page"`
	TotalTiles         int    `json:"total_tiles"`
	TilesBlockID       string `json:"tiles_block_id"`
	TilesComponentType string `json:"tiles_component_type"`
}

type TilesSection struct {
	BlockID    string
	Properties []PropertyCard
}
