package services

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"strings"
	"sync"

	"sparrow-rental-site/internal/preprocess"
	"sparrow-rental-site/models"
	"sparrow-rental-site/utils"

	"github.com/PuerkitoBio/goquery"
)

type TilesService struct {
	propertyService *PropertyService
	images          []string
	slots           chan struct{}
	templates       *template.Template
}

func NewTilesService(
	propertyService *PropertyService,
	images []string,
) (*TilesService, error) {
	templates, err := template.ParseFiles(
		"views/components/property-card.tpl",
		"views/components/property-tiles.tpl",
	)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to parse property templates: %w",
			err,
		)
	}

	return &TilesService{
		propertyService: propertyService,
		images:          images,
		slots:           make(chan struct{}, 4),
		templates:       templates,
	}, nil
}

func (s *TilesService) LoadSections(
	components []models.TilesComponent,
) []models.TilesSection {
	validComponents := make(
		[]models.TilesComponent,
		0,
		len(components),
	)

	for _, component := range components {
		if component.TilesComponentType != "property" {
			continue
		}

		if strings.TrimSpace(component.TilesBlockID) == "" {
			continue
		}

		validComponents = append(
			validComponents,
			component,
		)
	}

	sections := make(
		[]models.TilesSection,
		len(validComponents),
	)

	var wg sync.WaitGroup

	for i, component := range validComponents {
		wg.Add(1)

		go func(
			index int,
			component models.TilesComponent,
		) {
			defer wg.Done()

			s.slots <- struct{}{}
			defer func() { <-s.slots }()
			sections[index] = s.loadSection(component, slugForIndex(index))
		}(i, component)
	}

	wg.Wait()

	return sections
}

func (s *TilesService) loadSection(
	component models.TilesComponent,
	slug string,
) models.TilesSection {
	section := models.TilesSection{
		BlockID: component.TilesBlockID,
	}

	properties, err := s.propertyService.LoadProperties(
		slug,
	)
	if err != nil {
		log.Printf(
			"Failed to load properties for %q (block: %s): %v",
			slug,
			component.TilesBlockID,
			err,
		)

		return section
	}

	section.Properties = utils.BuildPropertyCards(
		properties,
		s.images,
	)

	log.Printf(
		"[PROPERTY SECTION] %s | Valid properties: %d",
		slug,
		len(section.Properties),
	)

	return section
}

func (s *TilesService) renderSection(
	section models.TilesSection,
) (string, error) {
	var buffer bytes.Buffer

	err := s.templates.ExecuteTemplate(
		&buffer,
		"property-tiles",
		section,
	)
	if err != nil {
		return "", fmt.Errorf(
			"failed to render block %q: %w",
			section.BlockID,
			err,
		)
	}

	return buffer.String(), nil
}

func (s *TilesService) ReplaceTiles(
	content string,
	components []models.TilesComponent,
) (string, error) {
	if len(components) == 0 {
		return content, nil
	}

	document, err := goquery.NewDocumentFromReader(
		strings.NewReader(content),
	)
	if err != nil {
		return "", fmt.Errorf(
			"failed to parse page HTML: %w",
			err,
		)
	}

	sections := s.LoadSections(components)

	if len(sections) == 0 {
		return content, nil
	}

	for _, section := range sections {
		renderedHTML, err := s.renderSection(section)
		if err != nil {
			return "", err
		}

		err = utils.ReplaceBlockHTML(
			document,
			section.BlockID,
			renderedHTML,
		)
		if err != nil {
			log.Printf(
				"Failed to replace property block: %v",
				err,
			)
		}
	}

	return document.Find("body").Html()
}

// RenderHome executes the prepared page directly, without DOM parsing.
func (s *TilesService) RenderHome(content string, components []models.TilesComponent) (string, error) {
	sections := s.LoadSections(components)
	return renderPreparedHome(content, sections)
}

func renderPreparedHome(content string, sections []models.TilesSection) (string, error) {
	// Render only the property templates, never interpret the CDN HTML as a template.
	tmpl, err := template.ParseFiles("views/components/property-card.tpl", "views/components/property-tiles.tpl")
	if err != nil {
		return "", err
	}
	pairs := make([]string, 0, 2*len(sections))
	for _, section := range sections {
		marker := preprocess.Placeholder(section.BlockID)
		if strings.Count(content, marker) != 1 {
			return "", fmt.Errorf("expected one placeholder for %q", section.BlockID)
		}
		var buffer bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buffer, "property-tiles", section); err != nil {
			return "", err
		}
		pairs = append(pairs, marker, buffer.String())
	}
	return strings.NewReplacer(pairs...).Replace(content), nil
}
