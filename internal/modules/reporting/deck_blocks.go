package reporting

import (
	"fmt"
	"slices"
)

// A deck carries the retained block schema. Copying the tree separates mutable
// chunk/overlay state from the immutable source, including array field values.
func copyDeckBlocks(source []ReportingBlock) ([]ReportingBlock, error) {
	blocks := make([]ReportingBlock, 0, len(source))
	for i, original := range source {
		block := original
		block.BlockOrdinal = i + 1
		block.ParentBlockID = cloneStringPtr(original.ParentBlockID)
		block.SourceRefs = append([]string{}, original.SourceRefs...)
		block.SupportRefs = append([]string{}, original.SupportRefs...)
		block.DisclosurePartitionRefs = append([]string{}, original.DisclosurePartitionRefs...)
		block.Fields = make([]ReportingField, 0, len(original.Fields))
		for _, field := range original.Fields {
			value, valid := admitReportingFieldValue(field.Value, true)
			if !valid {
				return nil, newRenderValidationError("slidev_source_invalid", "invalid_field_value_for_text")
			}
			field.Value = value
			field.DisplayLabel = cloneStringPtr(field.DisplayLabel)
			field.RawValueSHA256 = cloneStringPtr(field.RawValueSHA256)
			field.SourceRefs = append([]string{}, field.SourceRefs...)
			field.SupportRefs = append([]string{}, field.SupportRefs...)
			field.DisclosurePartitionRefs = append([]string{}, field.DisclosurePartitionRefs...)
			block.Fields = append(block.Fields, field)
		}
		children, err := copyDeckBlocks(original.Children)
		if err != nil {
			return nil, err
		}
		block.Children = children
		blocks = append(blocks, block)
	}
	return blocks, nil
}

// rebuildSectionBlocks assigns structural block identities, ordinals and
// container reference unions after a section's blocks are assembled.
func rebuildSectionBlocks(blocks []ReportingBlock, parent string, nested bool) {
	for i := range blocks {
		b := &blocks[i]
		b.BlockOrdinal = i + 1
		b.BlockID = fmt.Sprintf("%s.b%04d", parent, i+1)
		b.ParentBlockID = nil
		if nested {
			b.ParentBlockID = cloneStringPtr(&parent)
		}
		rebuildSectionBlocks(b.Children, b.BlockID, true)
		refs := emptyContainerRefs()
		for j := range b.Fields {
			b.Fields[j].FieldOrdinal = j + 1
			f := b.Fields[j]
			refs.include(f.SourceRefs, f.SupportRefs, f.DisclosurePartitionRefs)
		}
		for _, child := range b.Children {
			refs.include(child.SourceRefs, child.SupportRefs, child.DisclosurePartitionRefs)
		}
		refs = refs.normalized()
		b.SourceRefs, b.SupportRefs, b.DisclosurePartitionRefs = refs.source, refs.support, refs.partitions
	}
}

func resolveDeckLayout(contract TemplateContract, slide reportingDeckSlide) (TemplateLayout, error) {
	for _, layout := range contract.Layouts {
		if layout.LayoutID != slide.Layout {
			continue
		}
		var allowed func([]ReportingBlock) bool
		allowed = func(blocks []ReportingBlock) bool {
			for _, b := range blocks {
				if !slices.Contains(layout.AllowedBlockKinds, b.BlockKind) || !allowed(b.Children) {
					return false
				}
			}
			return true
		}
		if !allowed(slide.Blocks) {
			return TemplateLayout{}, newRenderValidationError("deck_model_invalid", "block_kind_not_allowed")
		}
		return layout, nil
	}
	return TemplateLayout{}, newRenderValidationError("deck_model_invalid", "invalid_scalar_value")
}
