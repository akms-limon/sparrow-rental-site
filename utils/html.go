package utils

import (
	"fmt"

	"github.com/PuerkitoBio/goquery"
)

func ReplaceBlockHTML(
	document *goquery.Document,
	blockID string,
	content string,
) error {

	block := document.Find("[id]").FilterFunction(
		func(_ int, selection *goquery.Selection) bool {
			id, exists := selection.Attr("id")

			return exists && id == blockID
		},
	)

	if block.Length() == 0 {
		return fmt.Errorf(
			"HTML block %q not found",
			blockID,
		)
	}

	block.SetHtml(content)

	return nil
}
