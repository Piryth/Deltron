package cli

import (
	"fmt"
	pb "piryth/ias/api/proto"
	"sort"
	"strings"
)

// Codes couleur ANSI pour le terminal
const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m" // CREATE (+)
	colorYellow = "\033[33m" // UPDATE (~)
	colorRed    = "\033[31m" // DELETE (-)
	colorBold   = "\033[1m"
)

type FieldDiff struct {
	Path     string // ex: "trigger.config.schedule" ou "graph.nodes[create_file].config.command"
	OldValue string
	NewValue string
}

type DetailedChange struct {
	ResourceId string
	Action     ActionType // ActionCreate, ActionUpdate, ActionDelete
	Desired    *pb.Workflow
	Current    *pb.Workflow
	FieldDiffs []FieldDiff
}

// ComputeFieldDiffs compare deux workflows et retourne les champs modifiés.
func ComputeFieldDiffs(current, desired *pb.Workflow) []FieldDiff {
	var diffs []FieldDiff

	if current.Name != desired.Name {
		diffs = append(diffs, FieldDiff{
			Path:     "name",
			OldValue: fmt.Sprintf("%q", current.Name),
			NewValue: fmt.Sprintf("%q", desired.Name),
		})
	}
	if current.Description != desired.Description {
		diffs = append(diffs, FieldDiff{
			Path:     "description",
			OldValue: fmt.Sprintf("%q", current.Description),
			NewValue: fmt.Sprintf("%q", desired.Description),
		})
	}

	// Trigger
	diffs = append(diffs, diffTrigger(current.Trigger, desired.Trigger)...)

	// Graph
	diffs = append(diffs, diffGraph(current.Graph, desired.Graph)...)

	return diffs
}

func diffTrigger(a, b *pb.Trigger) []FieldDiff {
	var diffs []FieldDiff
	if a == nil && b == nil {
		return diffs
	}
	if a == nil || b == nil {
		diffs = append(diffs, FieldDiff{
			Path:     "trigger",
			OldValue: formatPresence(a != nil),
			NewValue: formatPresence(b != nil),
		})
		return diffs
	}
	if a.Type != b.Type {
		diffs = append(diffs, FieldDiff{
			Path:     "trigger.type",
			OldValue: fmt.Sprintf("%q", a.Type),
			NewValue: fmt.Sprintf("%q", b.Type),
		})
	}
	diffs = append(diffs, diffStringMap("trigger.config", a.Config, b.Config)...)
	return diffs
}

func diffGraph(a, b *pb.Graph) []FieldDiff {
	var diffs []FieldDiff
	if a == nil && b == nil {
		return diffs
	}
	if a == nil || b == nil {
		diffs = append(diffs, FieldDiff{
			Path:     "graph",
			OldValue: formatPresence(a != nil),
			NewValue: formatPresence(b != nil),
		})
		return diffs
	}
	if a.Entrypoint != b.Entrypoint {
		diffs = append(diffs, FieldDiff{
			Path:     "graph.entrypoint",
			OldValue: fmt.Sprintf("%q", a.Entrypoint),
			NewValue: fmt.Sprintf("%q", b.Entrypoint),
		})
	}

	// Indexation des nodes par Id pour comparer sans dépendre de l'ordre
	mapA := make(map[string]*pb.Node, len(a.Nodes))
	mapB := make(map[string]*pb.Node, len(b.Nodes))
	allIds := make(map[string]struct{})

	for _, n := range a.Nodes {
		mapA[n.Id] = n
		allIds[n.Id] = struct{}{}
	}
	for _, n := range b.Nodes {
		mapB[n.Id] = n
		allIds[n.Id] = struct{}{}
	}

	sortedIds := make([]string, 0, len(allIds))
	for Id := range allIds {
		sortedIds = append(sortedIds, Id)
	}
	sort.Strings(sortedIds)

	for _, Id := range sortedIds {
		nodeA, inA := mapA[Id]
		nodeB, inB := mapB[Id]
		prefix := fmt.Sprintf("graph.nodes[%s]", Id)

		switch {
		case !inA && inB:
			diffs = append(diffs, FieldDiff{
				Path:     prefix,
				OldValue: "null",
				NewValue: formatNode(nodeB),
			})
		case inA && !inB:
			diffs = append(diffs, FieldDiff{
				Path:     prefix,
				OldValue: formatNode(nodeA),
				NewValue: "null",
			})
		default:
			if nodeA.Type != nodeB.Type {
				diffs = append(diffs, FieldDiff{
					Path:     prefix + ".type",
					OldValue: fmt.Sprintf("%q", nodeA.Type),
					NewValue: fmt.Sprintf("%q", nodeB.Type),
				})
			}
			if nodeA.OnSuccess != nodeB.OnSuccess {
				diffs = append(diffs, FieldDiff{
					Path:     prefix + ".on_success",
					OldValue: fmt.Sprintf("%q", nodeA.OnSuccess),
					NewValue: fmt.Sprintf("%q", nodeB.OnSuccess),
				})
			}
			diffs = append(diffs, diffStringMap(prefix+".config", nodeA.Config, nodeB.Config)...)
		}
	}

	return diffs
}

func diffStringMap(prefix string, a, b map[string]string) []FieldDiff {
	var diffs []FieldDiff
	keys := make(map[string]struct{})
	for k := range a {
		keys[k] = struct{}{}
	}
	for k := range b {
		keys[k] = struct{}{}
	}

	sortedKeys := make([]string, 0, len(keys))
	for k := range keys {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)

	for _, k := range sortedKeys {
		valA, inA := a[k]
		valB, inB := b[k]
		path := fmt.Sprintf("%s.%s", prefix, k)

		switch {
		case !inA && inB:
			diffs = append(diffs, FieldDiff{Path: path, OldValue: "(none)", NewValue: fmt.Sprintf("%q", valB)})
		case inA && !inB:
			diffs = append(diffs, FieldDiff{Path: path, OldValue: fmt.Sprintf("%q", valA), NewValue: "(removed)"})
		case valA != valB:
			diffs = append(diffs, FieldDiff{Path: path, OldValue: fmt.Sprintf("%q", valA), NewValue: fmt.Sprintf("%q", valB)})
		}
	}
	return diffs
}

// formatPresence takes a bool rather than the value itself: a nil *pb.Trigger
// wrapped in an interface is not == nil, which used to print "(present)".
func formatPresence(present bool) string {
	if !present {
		return "null"
	}
	return "(present)"
}

func formatNode(n *pb.Node) string {
	return fmt.Sprintf("{Id=%q type=%q config=%v}", n.Id, n.Type, n.Config)
}

// PrintTerraformStyle affiche un plan détaillé façon Terraform.
func PrintDetailedPlan(changes []DetailedChange) {
	if len(changes) == 0 {
		fmt.Printf("%sNo changes. Your infrastructure matches the configuration.%s\n", colorGreen, colorReset)
		return
	}

	var adds, updates, destroys int

	for _, c := range changes {
		fmt.Println()
		switch c.Action {
		case ActionCreate:
			adds++
			fmt.Printf("%s%s  # workflow.%s will be created%s\n", colorGreen, colorBold, c.ResourceId, colorReset)
			fmt.Printf("%s  + resource \"workflow\" %q {%s\n", colorGreen, c.ResourceId, colorReset)
			printWorkflowBlock(c.Desired, "      ", colorGreen, "+")
			fmt.Printf("%s    }%s\n", colorGreen, colorReset)

		case ActionUpdate:
			updates++
			fmt.Printf("%s%s  # workflow.%s will be updated in-place%s\n", colorYellow, colorBold, c.ResourceId, colorReset)
			fmt.Printf("%s  ~ resource \"workflow\" %q {%s\n", colorYellow, c.ResourceId, colorReset)
			for _, d := range c.FieldDiffs {
				fmt.Printf("      %s~ %s%s = %s%s%s -> %s%s%s\n",
					colorYellow, d.Path, colorReset,
					colorRed, d.OldValue, colorReset,
					colorGreen, d.NewValue, colorReset,
				)
			}
			fmt.Printf("%s    }%s\n", colorYellow, colorReset)

		case ActionDelete:
			destroys++
			fmt.Printf("%s%s  # workflow.%s will be destroyed%s\n", colorRed, colorBold, c.ResourceId, colorReset)
			fmt.Printf("%s  - resource \"workflow\" %q {%s\n", colorRed, c.ResourceId, colorReset)
			printWorkflowBlock(c.Current, "      ", colorRed, "-")
			fmt.Printf("%s    }%s\n", colorRed, colorReset)
		}
	}

	fmt.Printf("\n%s%sPlan:%s %d to add, %d to change, %d to destroy.\n",
		colorBold, colorReset, colorReset, adds, updates, destroys)
}

func printWorkflowBlock(wf *pb.Workflow, indent, color, prefix string) {
	if wf == nil {
		return
	}
	lines := []string{
		fmt.Sprintf("Id         = %q", wf.Id),
		fmt.Sprintf("name       = %q", wf.Name),
	}
	if wf.Trigger != nil {
		lines = append(lines, fmt.Sprintf("trigger    = { type = %q, config = %v }", wf.Trigger.Type, wf.Trigger.Config))
	}
	if wf.Graph != nil {
		lines = append(lines, fmt.Sprintf("entrypoint = %q", wf.Graph.Entrypoint))
		lines = append(lines, fmt.Sprintf("nodes      = %d item(s)", len(wf.Graph.Nodes)))
	}
	for _, line := range lines {
		fmt.Printf("%s%s%s %s%s\n", indent, color, prefix, strings.TrimSpace(line), colorReset)
	}
}
