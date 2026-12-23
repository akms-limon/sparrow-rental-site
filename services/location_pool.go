package services

var locationPool = [...]string{
	"usa:california:san-francisco",
	"usa:california:los-angeles",
	"usa:florida:destin",
	"usa",
	"usa:california",
	"usa:florida",
	"usa:california:san-francisco:fisherman-s-wharf",
	"usa:california:san-francisco:union-square",
	"usa:california:los-angeles:hollywood",
	"usa:california:los-angeles:venice",
	"usa:florida:destin:crystal-beach",
	"usa:florida:destin:holiday-isle",
}

func slugForIndex(index int) string { return locationPool[index%len(locationPool)] }
