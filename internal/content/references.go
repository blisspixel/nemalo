package content

import (
	"context"
	"fmt"
	"strings"
)

// Check the largest legal continuation offset before issuing any reference.
// JSON escaping can expand otherwise short source identifiers considerably.
func referenceFits(part, member, memberHash string) bool {
	c := cursor{SchemaVersion: 1, AssetID: "sha256:" + strings.Repeat("0", 64), Extractor: structuredExtractor, RepresentationID: "sha256:" + strings.Repeat("0", 64), Unit: maxUnits - 1, Offset: maxText, Part: part, Representation: "epub-structure/1", Member: member, MemberSHA256: memberHash, MaxBytes: 65536}
	return len(encodeCursor(c)) <= 2048
}

func resolveLinks(ctx context.Context, docs []document) error {
	members := map[string]int{}
	partIndex := make([]map[string]struct{}, len(docs))
	for i, d := range docs {
		members[d.unit.Member] = i
		idx := make(map[string]struct{}, len(d.parts))
		for _, part := range d.parts {
			if part.ID != "" {
				idx[part.ID] = struct{}{}
			}
		}
		partIndex[i] = idx
	}
	graph := map[string][]string{}
	sources := map[*Link]string{}
	node := func(unit int, part string) string { return fmt.Sprintf("%d/%s", unit, part) }
	for unit, d := range docs {
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, p := range d.parts {
			graph[node(unit, p.Parent)] = append(graph[node(unit, p.Parent)], node(unit, p.ID))
		}
		for _, p := range d.parts {
			link := p.Link
			if link == nil {
				continue
			}
			member, fragment, status := localReference(d.unit.Member, link.Href)
			link.Status = status
			if status != "local" {
				continue
			}
			target, ok := members[member]
			if !ok {
				link.Status = "outside_reading_order"
				continue
			}
			link.TargetUnit = target
			link.Status = "resolved"
			if fragment != "" {
				link.TargetPart = "id:" + fragment
				if _, found := partIndex[target][link.TargetPart]; !found {
					link.Status = "missing_fragment"
					continue
				}
			}
			sources[link] = node(unit, p.ID)
			graph[node(unit, p.ID)] = append(graph[node(unit, p.ID)], node(target, link.TargetPart))
		}
	}
	// Detect cycles in O(V + E) using Tarjan strongly connected components.
	// A link u -> v lies on a cycle iff u == v or u and v share an SCC.
	index := 0
	indices := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	scc := map[string]int{}
	sccID := 0
	var stack []string
	var tarjan func(string) error
	type frame struct {
		v    string
		next int
	}
	tarjan = func(start string) error {
		call := []frame{{v: start}}
		indices[start] = index
		low[start] = index
		index++
		stack = append(stack, start)
		onStack[start] = true
		for len(call) > 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
			top := &call[len(call)-1]
			edges := graph[top.v]
			if top.next < len(edges) {
				w := edges[top.next]
				top.next++
				if _, visited := indices[w]; !visited {
					indices[w] = index
					low[w] = index
					index++
					stack = append(stack, w)
					onStack[w] = true
					call = append(call, frame{v: w})
				} else if onStack[w] && indices[w] < low[top.v] {
					low[top.v] = indices[w]
				}
				continue
			}
			v := top.v
			call = call[:len(call)-1]
			if len(call) > 0 {
				parent := call[len(call)-1].v
				if low[v] < low[parent] {
					low[parent] = low[v]
				}
			}
			if low[v] == indices[v] {
				for {
					w := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					onStack[w] = false
					scc[w] = sccID
					if w == v {
						break
					}
				}
				sccID++
			}
		}
		return nil
	}
	for _, src := range sources {
		if _, visited := indices[src]; !visited {
			if err := tarjan(src); err != nil {
				return err
			}
		}
	}
	for link, source := range sources {
		target := node(link.TargetUnit, link.TargetPart)
		if target == source || scc[source] == scc[target] {
			link.Cyclic = true
		}
	}
	return nil
}

func bindReferences(docs []document, assetID, representationID string) {
	partStarts := make([]map[string]int, len(docs))
	for unit, d := range docs {
		idx := make(map[string]int, len(d.parts))
		for _, target := range d.parts {
			if target.ID != "" {
				idx[target.ID] = target.Start
			}
		}
		partStarts[unit] = idx
	}
	for unit, d := range docs {
		for i := range d.parts {
			p := &d.parts[i]
			p.Locator = &Locator{SchemaVersion: 1, AssetID: assetID, Extractor: structuredExtractor, RepresentationID: representationID, Unit: unit, Start: p.Start, End: p.End, Member: d.unit.Member, OffsetUnit: "utf8_bytes"}
			base := cursor{SchemaVersion: 1, AssetID: assetID, Extractor: structuredExtractor, RepresentationID: representationID, Unit: unit, Offset: p.Start, Representation: "epub-structure/1", Part: p.ID}
			p.Reference = encodeCursor(base)
			base.Representation, base.Offset = "epub-source/1", p.SourceStart
			p.SourceReference = encodeCursor(base)
			if p.Link != nil && p.Link.Status == "resolved" {
				base.Unit, base.Part, base.Offset, base.Representation = p.Link.TargetUnit, p.Link.TargetPart, 0, "epub-structure/1"
				if start, ok := partStarts[base.Unit][base.Part]; ok {
					base.Offset = start
				}
				p.Link.Reference = encodeCursor(base)
			}
			if p.Image != nil && p.Image.Status == "local_resource" {
				base.Unit, base.Part, base.Offset, base.Representation = unit, p.ID, 0, "epub-structure/1"
				base.Member, base.MemberSHA256 = p.Image.Member, p.Image.SHA256
				p.Image.Reference = encodeCursor(base)
			}
		}
	}
}
