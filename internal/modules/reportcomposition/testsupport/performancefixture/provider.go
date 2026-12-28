package performancefixture

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	fixture "github.com/JochiRaider/cartulary/internal/testutil/performancefixture"
)

// Workload is the deck a fixture contract describes: Slides slides, each one
// row with a diagram block DiagramColumns wide and a text block TextColumns
// wide, each diagram a flowchart of DiagramBoxes boxes in a chain.
type Workload struct {
	Title          string
	Slides         int
	DiagramColumns int
	TextColumns    int
	DiagramBoxes   int
}

// Provider creates the fixture's one deck for the incident's analyst. It
// keeps the deck's identity for the semantic validator; its receipt holds
// counts only.
type Provider struct {
	owner      *reportcomposition.PerformanceFixtureContribution
	descriptor fixture.Descriptor
	title      string
	document   reportcomposition.Deck
	attempted  bool
	created    reportcomposition.PerformanceFixtureDeckResult
}

func New(owner *reportcomposition.PerformanceFixtureContribution, descriptor fixture.Descriptor, workload Workload) (*Provider, error) {
	document, err := Document(workload)
	if err != nil {
		return nil, err
	}
	if owner == nil || descriptor.OwnerID != "module.reportcomposition" ||
		!maps.Equal(descriptor.ExpectedCounts, map[string]int{"decks": 1, "slides": workload.Slides}) {
		return nil, errors.New("report composition fixture contribution is incompatible")
	}
	descriptor.Dependencies = slices.Clone(descriptor.Dependencies)
	descriptor.ExpectedCounts = maps.Clone(descriptor.ExpectedCounts)
	return &Provider{owner: owner, descriptor: descriptor, title: workload.Title, document: document}, nil
}

// Document is the workload's deck. Slide n is "slide_nn"; its blocks are
// "diagram_nn" and "text_nn".
func Document(workload Workload) (reportcomposition.Deck, error) {
	if strings.TrimSpace(workload.Title) == "" || workload.Slides < 1 || workload.Slides > 99 ||
		workload.DiagramColumns < 1 || workload.TextColumns < 1 || workload.DiagramColumns+workload.TextColumns != 12 ||
		workload.DiagramBoxes < 2 {
		return reportcomposition.Deck{}, errors.New("report composition fixture workload is invalid")
	}
	slides := make([]reportcomposition.Slide, 0, workload.Slides)
	for n := 1; n <= workload.Slides; n++ {
		number := fmt.Sprintf("%02d", n)
		var mermaid strings.Builder
		mermaid.WriteString("flowchart LR\n")
		for box := 1; box < workload.DiagramBoxes; box++ {
			fmt.Fprintf(&mermaid, "  Box%d_%d --> Box%d_%d\n", n, box, n, box+1)
		}
		slides = append(slides, reportcomposition.Slide{
			SlideID: "slide_" + number,
			Title:   fmt.Sprintf("Finding %d", n),
			Rows: []reportcomposition.Row{{Columns: []reportcomposition.Column{
				{Width: int64(workload.DiagramColumns), Blocks: []reportcomposition.Block{{
					BlockID: "diagram_" + number, Kind: reportcomposition.BlockKindDiagram, Sources: []reportcomposition.Source{},
					Diagram: &reportcomposition.DiagramBody{
						Mermaid: mermaid.String(), Marks: []reportcomposition.Mark{},
						Positions: []reportcomposition.Position{}, Reveals: []reportcomposition.Reveal{},
						DimmedBoxes: []string{},
					},
				}}},
				{Width: int64(workload.TextColumns), Blocks: []reportcomposition.Block{{
					BlockID: "text_" + number, Kind: reportcomposition.BlockKindText, Sources: []reportcomposition.Source{},
					Text: &reportcomposition.TextBody{Content: []reportcomposition.TextNode{reportcomposition.List{
						Kind: reportcomposition.TextNodeList,
						Items: []reportcomposition.ListItem{
							{Content: []reportcomposition.InlineItem{reportcomposition.Run{Kind: reportcomposition.InlinePlain, Text: fmt.Sprintf("Observation %d", n)}}},
							{Content: []reportcomposition.InlineItem{reportcomposition.Run{Kind: reportcomposition.InlinePlain, Text: fmt.Sprintf("Seen on host %d", n)}}},
						},
					}}, Size: "normal"},
				}}},
			}}},
		})
	}
	return reportcomposition.Deck{SchemaID: reportcomposition.DocumentSchemaID, Slides: slides}, nil
}

func (p *Provider) Descriptor() fixture.Descriptor {
	descriptor := p.descriptor
	descriptor.Dependencies = slices.Clone(descriptor.Dependencies)
	descriptor.ExpectedCounts = maps.Clone(descriptor.ExpectedCounts)
	return descriptor
}

// Deck is the created deck, zero before Apply succeeds.
func (p *Provider) Deck() reportcomposition.PerformanceFixtureDeckResult { return p.created }

func (p *Provider) Apply(ctx context.Context, state *fixture.BuildState) (fixture.Receipt, error) {
	if p.attempted {
		return fixture.Receipt{}, errors.New("report composition fixture contribution cannot be retried")
	}
	p.attempted = true
	if state == nil || len(state.PrincipalUserIDs) != 1 {
		return fixture.Receipt{}, errors.New("report composition fixture requires one analyst and an incident")
	}
	incidentID, err := uuid.Parse(state.IncidentID)
	if err != nil {
		return fixture.Receipt{}, err
	}
	analystID, err := uuid.Parse(state.PrincipalUserIDs[0])
	if err != nil {
		return fixture.Receipt{}, err
	}
	created, err := p.owner.CreatePerformanceFixtureDeck(ctx, reportcomposition.PerformanceFixtureDeck{
		ActorUserID: analystID, IncidentID: incidentID, Title: p.title, Document: p.document, Now: time.Now().UTC(),
	})
	if err != nil {
		return fixture.Receipt{}, err
	}
	counts := map[string]int{"decks": 1, "slides": len(p.document.Slides)}
	if !maps.Equal(counts, p.descriptor.ExpectedCounts) {
		return fixture.Receipt{}, errors.New("report composition fixture receipt population diverged")
	}
	p.created = created
	return fixture.Receipt{ContributionID: p.descriptor.ContributionID, Version: p.descriptor.Version, OwnerID: p.descriptor.OwnerID, Counts: counts}, nil
}
