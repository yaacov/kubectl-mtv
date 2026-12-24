---
name: update-forklift-version
description: Fetch the latest kubev2v/forklift Go dependency and produce an update plan from observed diffs. Use when bumping the forklift version, checking upstream CRD or settings changes, or planning kubectl-mtv adaptations. Does not implement CLI or settings code.
---

# Updating the Forklift Dependency

Two steps: fetch latest, then plan from observed changes.
Do not implement kubectl-mtv CLI, flags, inventory, or settings-list changes. Do not commit -- the user will commit when ready.

1. **Fetch latest** -- `go get @latest`, tidy, vendor, build.
2. **Inspect and plan** -- diff the previous module against the new tree, verify the settings lists against the forklift spec (offline check), present an update plan, and **stop**.

Settings need no codegen: kubectl-mtv discovers the ForkliftController schema
from the installed CRD at runtime (`pkg/cmd/settings/catalog.go`). A forklift
bump does not require settings changes for new fields to work -- they appear
in `--all` automatically. The hand-maintained lists
(`categories_generated.go`) only affect display/grouping and the default
view (the `feature` category is what shows without --all), and that is what
this step checks.

---

## Step 1: Fetch Latest

Record the current version from `go.mod` **before** fetching (needed for the Step 2 diff):

```bash
grep 'kubev2v/forklift' go.mod
```

Then fetch latest:

```bash
GOFLAGS=-mod=mod GOPROXY=https://proxy.golang.org,direct \
  go get github.com/kubev2v/forklift@latest
go mod tidy
go mod vendor
go build ./...
```

If the build fails, report the errors and stop. Do not wait for a version approval; do not pin a specific version.

---

## Step 2: Inspect and Plan

`vendor/` is gitignored, so `git diff -- vendor/...` is always empty. Compare the **previous module cache** against the newly vendored tree. Use the old pseudo-version recorded in Step 1 (or `git show HEAD:go.mod`):

```bash
OLD="$(go env GOMODCACHE)/github.com/kubev2v/forklift@<old-pseudo-version>"
NEW="vendor/github.com/kubev2v/forklift"

# Settings source
diff -u "$OLD/pkg/apis/forklift/v1beta1/forkliftcontroller.go" \
        "$NEW/pkg/apis/forklift/v1beta1/forkliftcontroller.go"

# CRD types
diff -rq "$OLD/pkg/apis" "$NEW/pkg/apis"
diff -ru "$OLD/pkg/apis/forklift/v1beta1" "$NEW/pkg/apis/forklift/v1beta1"

# Inventory REST is not in vendor (kubectl-mtv only vendors APIs it imports).
# Source of truth is Forklift handler registration, not kubectl-mtv client.go.
# Legacy: pkg/controller/provider/web  Newer: pkg/provider/<name>/inventory
NEW_MOD="$(GOFLAGS=-mod=mod go list -m -f '{{.Dir}}' github.com/kubev2v/forklift)"
for rel in pkg/controller/provider/web pkg/provider; do
  OLD_DIR="$OLD/$rel"
  NEW_DIR="$NEW_MOD/$rel"
  if [ ! -d "$NEW_DIR" ]; then
    echo "Inventory directory absent: $NEW_DIR" >&2
  elif [ ! -d "$OLD_DIR" ]; then
    echo "Inventory directory absent: $OLD_DIR" >&2
  else
    diff -rq "$OLD_DIR" "$NEW_DIR"
  fi
done
```

Settings are discovered from the installed CRD at runtime -- there is no codegen and nothing to regenerate. What must be checked is the hand-maintained lists against the NEW upstream spec.

First, run the offline check (CI helper; no cluster needed -- it resolves the forklift module selected by go.mod via `go list -m`, or accepts an explicit path):

```bash
./scripts/check-settings-schema.sh           # offline, no cluster
# or against a specific spec file:
./scripts/check-settings-schema.sh path/to/forkliftcontroller.go
```

It exits non-zero if a pinned category no longer exists upstream (investigate removal vs rename). Runtime ignores stale pins (CRD is the source of truth); CI fails so the drift gets investigated. It also prints an informational section:

- `Uncategorized in schema` -- new upstream fields; pin a category in `categories_generated.go` if you want one, otherwise leave `unclassified` (optional). A field pinned to `CategoryFeature` becomes part of the default view

The strict fixture test (`TestCategoryByName_AllExistInCRD`) compares the pinned category list against the captured CRD dump in `pkg/cmd/settings/testdata/forkliftcontroller_crd.json`. When the CRD changes, the fixture must be refreshed from a cluster with the new operator:

```bash
# oc get crd forkliftcontrollers.forklift.konveyor.io -o json > pkg/cmd/settings/testdata/forkliftcontroller_crd.json
go test ./pkg/cmd/settings/   # fail loudly on drift
```

The fixture refresh is part of the plan you present (not something to do silently). If no cluster with the new operator is available, say so in the plan and rely on the offline check only.

Then present the plan and **stop**. Do not edit CLI, flags, inventory, or the settings lists.

Show:

- Version bump (old -> new from `go.mod`)
- Settings: output of `./scripts/check-settings-schema.sh`; upstream fields added/removed/renamed; for each NEW field a proposed decision: pin `CategoryFeature` (default view) / another category / leave `unclassified` (not in default view). New fields need NO code changes to work -- pins are display decisions
- Settings: whether the CRD fixture needs refreshing; whether any pinned name was removed upstream (investigate each -- removal vs rename, never a blind delete)
- CRDs: each new/changed field, enum, or type, with the kubectl-mtv files that would change
- Inventory: new endpoints or provider types, if known
- What you recommend vs what is optional / needs a decision

A new `ProviderType` is a full feature, not a silent bump. Note it in the plan as a scope decision (recognition only, create/patch, or full inventory and mappers). Do not start implementing it.

The plan should follow what the diffs actually show. Unexpected upstream changes happen; the lists below are usual places to look, not an exhaustive checklist.

---

## Planning Reference

There is no codegen from upstream types. Settings are discovered from the installed ForkliftController CRD at runtime (`pkg/cmd/settings/catalog.go`); there is no generator for Plan/Provider/mapping/host/hook CRDs or inventory handlers either -- those CLI and inventory changes are planned by reading the diffs and naming the kubectl-mtv files that would change.

Correctness checks already in this workflow:

- `go build ./...` -- kubectl-mtv still compiles against the new Forklift types (renamed/removed fields, broken imports). It does not catch new optional fields, new enum values, or inventory JSON changes.
- `./scripts/check-settings-schema.sh` -- offline CI helper; every `categories_generated.go` pin still exists in the forklift spec selected by `go.mod`; non-zero exit means investigate upstream removal/rename. Also reports new (uncategorized) fields.
- `go test ./pkg/cmd/settings/` -- fixture-based tests (`pkg/cmd/settings/testdata/forkliftcontroller_crd.json`); refresh the fixture from the new operator to catch schema changes.

There is no tool that checks whether create/patch/describe flags or inventory columns cover the CRD. Missing flags do not fail the build. If `go build` fails, report the errors in the plan and stop.

### Settings

Settings come from the installed ForkliftController CRD at runtime (single source of truth). No regeneration step exists or is needed:

- `pkg/cmd/settings/catalog.go` -- CRD schema -> SettingDefinition mapping; discovers fields, types, defaults, descriptions. Works automatically for new upstream fields (they show up in `--all`)
- `pkg/cmd/settings/categories_generated.go` -- `categoryByName`: best-effort display category per known field (hand-maintained nicety; unlisted fields show as `unclassified`). The `feature` category is visible in the default view; everything else is hidden (`--all` only)
- `pkg/cmd/settings/types.go` -- type definitions and category order
- `pkg/cmd/settings/testdata/forkliftcontroller_crd.json` -- captured CRD dump for fixture tests; refresh when the operator's CRD changes

Drift rules (apply in this order when the checks fail):

1. `categoryByName` entry missing from the spec -> likely upstream removed/renamed the field. Investigate the `forkliftcontroller.go` diff; only then remove/rename the entry. Never delete to make a check pass.
2. Field in the spec with no category pin -> shows as `unclassified`; add a `categoryByName` entry only if you want it grouped (optional).
3. Field that should appear in the default view -> pin it to `CategoryFeature` in `categories_generated.go`. Note: new upstream fields are hidden by default (`--all` only) until pinned to `feature`; flag proposed promotions in the plan.
4. A brand-new category -> needs `SettingCategory` / `CategoryOrder` in `types.go` plus entries in `categories_generated.go`; call it out in the plan.

CRD-test expectation: after a fixture refresh, `TestCategoryByName_AllExistInCRD` pins exactly what remains -- it fails loudly so removals are investigated, not missed.

### Plan CRD

```text
vendor/github.com/kubev2v/forklift/pkg/apis/forklift/v1beta1/plan.go     # PlanSpec, PlanStatus
vendor/github.com/kubev2v/forklift/pkg/apis/forklift/v1beta1/plan/vm.go  # plan.VM struct
```

New or changed PlanSpec / VM fields typically affect create, patch, and describe (`cmd/create/plan.go`, `cmd/patch/plan.go`, `pkg/cmd/patch/plan/plan.go`, `pkg/cmd/describe/plan/describe.go`). Mention MCP help if flags would change.

### Other CRDs

```text
vendor/github.com/kubev2v/forklift/pkg/apis/forklift/v1beta1/provider.go  # ProviderSpec, ProviderType
vendor/github.com/kubev2v/forklift/pkg/apis/forklift/v1beta1/mapping.go   # NetworkPair, StoragePair, DestinationNetwork
vendor/github.com/kubev2v/forklift/pkg/apis/forklift/v1beta1/host.go
vendor/github.com/kubev2v/forklift/pkg/apis/forklift/v1beta1/hook.go
```

Usual signals: new `ProviderType` constants, mapping pair fields, `StorageVendorProduct` values, `DestinationNetwork.Type` values, `MigrationType` constants, `ProviderSpec.Settings` keys.

### Inventory

Inventory is consumed via REST (`pkg/util/client/inventory.go`), not vendored Go types. JSON is decoded into `map[string]interface{}`, so upstream changes will not fail the build but can break output.

**Source of truth is Forklift handler registration**, not kubectl-mtv.

1. Start at `pkg/controller/provider/web/doc.go` `All()` -- that is the live mux. It appends each provider's `Handlers()` plus AAP.
2. For each provider, read that package's `Handlers()` (usually `doc.go`) and the route constants (`*Collection`, `*Root`, or `e.GET(...)` in `AddRoutes`). Those strings are the HTTP collections.
3. Legacy providers live under `pkg/controller/provider/web/<type>/`. EC2 (and any later provider using the same layout) lives under `pkg/provider/<name>/inventory/web`.
4. A collector walking a vSphere/oVirt object type is **not** an inventory endpoint. Resource pools are collected while walking VMs; there is no `/resourcepools` handler.

Then, and only then, look at kubectl-mtv as a **consumer**:

- `pkg/cmd/get/inventory/` list functions choose the collection per provider type (often remapping: vSphere storage -> `datastores`, oVirt storage -> `storagedomains`, Nutanix storage -> `storagecontainers`, OpenShift network -> `networkattachmentdefinitions`).
- `pkg/cmd/get/inventory/client.go` is a bag of HTTP helpers, not a catalog. Do not add CLI types from it. Collection strings must match Forklift route constants. OpenStack Nova instances are at `vms` (`GetInstances` is an alias); OVA disks are at `disks`.
- Cobra wiring is `cmd/get/inventory_*.go`. A new Forklift collection is a plan item only if kubectl-mtv should expose it. Forklift also serves `tree` and `workloads`; kubectl-mtv does not need a command for every handler.

AAP is not provider-scoped: `GET /aap/job-templates`.

Never plan a new inventory command, collection path, or e2e probe from kubectl-mtv docs/`client.go`/guide text. If Forklift has no handler for that path, the cluster will 404.
