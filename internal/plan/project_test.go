package plan_test

import (
	"reflect"
	"testing"

	"github.com/Xantibody/canopus/internal/plan"
)

func TestParseReadsNothingFromEmptyOutput(t *testing.T) {
	t.Parallel()

	got := plan.Parse("")

	if len(got.Projects) != 0 {
		t.Errorf("Parse(\"\").Projects = %#v, want none", got.Projects)
	}
}

func TestParseReadsEachProjectWithItsResult(t *testing.T) {
	t.Parallel()

	got := plan.Parse(`== app/storage
Refreshing state...

Plan: 1 to add, 0 to change, 0 to destroy.
== infra/state
No changes. Infrastructure is up-to-date.
== app/broken
Refreshing state...
`)

	want := []plan.Project{
		{Path: "app/storage", Result: "1 to add, 0 to change, 0 to destroy"},
		{Path: "infra/state", Result: "No changes"},
		{Path: "app/broken"},
	}
	if !reflect.DeepEqual(got.Projects, want) {
		t.Errorf("Parse().Projects =\n%#v\nwant\n%#v", got.Projects, want)
	}
}

func TestParseReadsTheResourcesOfTheExecutionPlan(t *testing.T) {
	t.Parallel()

	got := plan.Parse(`== app/storage
Execution Plan:

  -/+ test.test.Widget web_acl (must be replaced)
      external_name: 'edge-old' → 'edge-new' (forces replacement)
      # (1 unchanged attribute hidden)
  ~ awscc.ec2.Vpc vpc
      config:
          settings:
            ~ mode: 'basic' → 'advanced'
        │
        └─ + awscc.ec2.Subnet subnet
              cidr_block: '10.0.1.0/24'
  ▾ module "cluster" (./modules/cluster)
  + aws.route53.RecordSet (N records after cert resolves)

Plan: 1 to add, 1 to change, 1 to replace, 0 to destroy.
       N to add after cert resolves.
`)

	want := []plan.Section{{
		Kind:    plan.ExecutionPlan,
		Heading: "Execution Plan",
		Resources: []plan.Resource{
			{Symbol: "-/+", Address: "test.test.Widget.web_acl", Note: "(must be replaced)", Lines: []plan.Line{
				{Indent: 0, Text: "external_name: 'edge-old' → 'edge-new' (forces replacement)"},
				{Indent: 0, Text: "# (1 unchanged attribute hidden)"},
			}},
			{Symbol: "~", Address: "awscc.ec2.Vpc.vpc", Lines: []plan.Line{
				{Indent: 0, Text: "config:"},
				{Indent: 4, Text: "settings:"},
				{Indent: 6, Text: "~ mode: 'basic' → 'advanced'"},
			}},
			{Symbol: "+", Address: "awscc.ec2.Subnet.subnet", Lines: []plan.Line{
				{Indent: 0, Text: "cidr_block: '10.0.1.0/24'"},
			}},
			{Symbol: "▾", Address: `module "cluster"`, Note: "(./modules/cluster)"},
			{Symbol: "+", Address: "aws.route53.RecordSet", Note: "(N records after cert resolves)"},
		},
	}}
	if len(got.Projects) != 1 || !reflect.DeepEqual(got.Projects[0].Sections, want) {
		t.Errorf("Parse().Projects =\n%#v\nwant one project with sections\n%#v", got.Projects, want)
	}
}

func TestParseReadsDirectiveUpdatesAndOtherSections(t *testing.T) {
	t.Parallel()

	got := plan.Parse(`== app/storage
Execution Plan:


State-only directive updates:

  ~ r2.Bucket.jobs
    prevent_destroy: true -> false

Exports:

  + new_export: String = 'hello'
  ~ changed: Int = 42 → 100

Plan: 0 to add, 0 to change, 0 to destroy, 1 resource directive change.
`)

	want := []plan.Section{
		{Kind: plan.ExecutionPlan, Heading: "Execution Plan"},
		{Kind: plan.DirectiveUpdates, Heading: "State-only directive updates", Resources: []plan.Resource{
			{Symbol: "~", Address: "r2.Bucket.jobs", Lines: []plan.Line{{Indent: 0, Text: "prevent_destroy: true -> false"}}},
		}},
		{Kind: plan.Other, Heading: "Exports", Lines: []string{
			"+ new_export: String = 'hello'",
			"~ changed: Int = 42 → 100",
		}},
	}
	if len(got.Projects) != 1 || !reflect.DeepEqual(got.Projects[0].Sections, want) {
		t.Errorf("Parse().Projects =\n%#v\nwant one project with sections\n%#v", got.Projects, want)
	}
}
