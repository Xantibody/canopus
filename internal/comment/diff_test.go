package comment

import (
	"testing"

	"github.com/Xantibody/canopus/internal/plan"
)

func TestDiffShowsEachChangeAsADyffBlock(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, plan, want string
	}{
		{
			name: "a resource added shows all its lines as added",
			plan: `
  + r2.Bucket logs
      name: 'logs'
      creation_date: (known after apply)
`,
			want: `@@ app/storage r2.Bucket.logs @@
! + resource added
+ name: 'logs'
+ creation_date: (known after apply)
`,
		},
		{
			name: "an update shows one block per top-level attribute, without the hidden ones",
			plan: `
  ~ r2.Bucket jobs
      storage_class: Standard → InfrequentAccess
      # (2 unchanged attributes hidden)
`,
			want: `@@ app/storage r2.Bucket.jobs storage_class @@
! ± value change
- Standard
+ InfrequentAccess
`,
		},
		{
			name: "a replace names itself, then the attributes that force it",
			plan: `
  -/+ test.test.Widget web_acl (must be replaced)
      port: 443 → 8443 (forces replacement)
`,
			want: `@@ app/storage test.test.Widget.web_acl @@
! ± resource replaced (must be replaced)

@@ app/storage test.test.Widget.web_acl port @@
! ± value change (forces replacement)
- 443
+ 8443
`,
		},
		{
			name: "a nested change keeps its depth and splits into before and after",
			plan: `
  ~ awscc.iam.RolePolicy policy
      statement:
        ~ {
            config:
              ~ log_level: 'info' → 'debug'
          }
`,
			want: `@@ app/storage awscc.iam.RolePolicy.policy statement @@
! ± value change
  {
    config:
-       log_level: 'info'
+       log_level: 'debug'
  }
`,
		},
		{
			name: "a list element added or removed is marked up to its closing brace",
			plan: `
  ~ awscc.elasticloadbalancingv2.Listener rotated
      default_actions:
        + {
            issuer: 'https://issuer.example.com'
          }
        - {
            issuer: 'https://old.example.com'
          }
`,
			want: `@@ app/storage awscc.elasticloadbalancingv2.Listener.rotated default_actions @@
! ± value change
+ {
+   issuer: 'https://issuer.example.com'
+ }
- {
-   issuer: 'https://old.example.com'
- }
`,
		},
		{
			name: "removing from state leaves the resource itself",
			plan: `
  ~ awscc.ec2.Subnet legacy-subnet (remove from state)
`,
			want: `@@ app/storage awscc.ec2.Subnet.legacy-subnet @@
! - removed from state (state only)
`,
		},
		{
			name: "any other kind is named, with its lines as context",
			plan: `
  <- awscc.ec2.Vpc imported-vpc (import: vpc-0abc123def456)
      id: vpc-0abc123def456
`,
			want: `@@ app/storage awscc.ec2.Vpc.imported-vpc @@
! ← resource imported (import: vpc-0abc123def456)
  id: vpc-0abc123def456
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := diff(plan.Parse("== app/storage\nExecution Plan:\n" + tt.plan + "\nPlan: 1 to add.\n"))

			if got != tt.want {
				t.Errorf("diff() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestDiffShowsDirectiveUpdatesAndOtherSections(t *testing.T) {
	t.Parallel()

	got := diff(plan.Parse(`== app/storage
Execution Plan:

State-only directive updates:

  ~ r2.Bucket.jobs
    prevent_destroy: true -> false

Exports:

  ~ changed: Int = 42 → 100

Plan: 0 to add, 0 to change, 0 to destroy, 1 resource directive change.
`))

	want := `@@ app/storage r2.Bucket.jobs directives.prevent_destroy @@
! ± value change (state only)
- true
+ false

@@ app/storage @@
! Exports
  ~ changed: Int = 42 → 100
`
	if got != want {
		t.Errorf("diff() =\n%s\nwant\n%s", got, want)
	}
}
