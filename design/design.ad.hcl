# Core design root, operating premises, stakeholders, needs, constraints,
# assumptions, and Level 0 / Level 1 architecture for the adhcl CLI tool.
#
# This model describes the implemented adhcl tool (version, validate, and
# diagram including the interactive workbench with six systems engineering
# diagrams). Authored
# influences and matrices represent the design's causal model; they do not
# establish reviewed support or empirical proof.

source "axiomatic_design_doc" {
  title = "adhcl v0.1.0 axiomatic design and v0.2.0 diagram extension"
  url   = "../docs/axiomatic-design.md"
}

source "diagram_plan" {
  title = "adhcl diagram implementation plan"
  url   = "../docs/plans/diagram-implementation-plan.md"
}

source "systems_plan" {
  title = "Systems engineering diagrams plan"
  url   = "../docs/plans/systems-engineering-diagrams-plan.md"
}

source "workbench_plan" {
  title = "Diagram workbench plan"
  url   = "../docs/plans/diagram-workbench-plan.md"
}

source "workbench_source_and_theme" {
  title = "Maintainer request: a raw .ad.hcl source panel and a dark mode switch for the diagram workbench"
}

source "reader_sections" {
  title = "Maintainer request: one diagram page that serves Axiomatic Design experts, product people, and engineers, and holds only facts that adhcl derives from the .ad.hcl files"
}

source "readme" {
  title = "adhcl README and command reference"
  url   = "../README.md"
}

source "spec_pin" {
  title = "Pinned RequirementsHCL language and conformance assets"
  url   = "../docs/conformance/pin.md"
}

design "adhcl" {
  boundary = "Offline, read-only Go command-line tool adhcl covering the version, validate, and diagram subcommands over requirements_hcl/core/1 files, immediate core directories, and explicit .ad.project.hcl manifests with three built-in owners. The diagram subcommand emits one self-contained interactive design workbench (an overview and three reader sections for product people, engineers, and Axiomatic Design readers, an operating-context switcher, a source panel that shows the raw .ad.hcl text of a record, a light and a dark color theme, and six systems engineering diagrams: requirement diagram, functional decomposition tree, requirements traceability matrix, module structure, measures tree, and module junction). Excludes expression evaluation, network access, plugin installation, live infrastructure observation, external behavior model resolution, watch servers, SysML XMI interchange, and proof of system implementation."
  level    = "architecture"
  workload = workload.semantic_changes
  cites    = [source.axiomatic_design_doc, source.diagram_plan, source.systems_plan, source.workbench_plan, source.workbench_source_and_theme, source.reader_sections, source.readme, source.spec_pin]
}

workload "semantic_changes" {
  description = "Single .ad.hcl core files, immediate core directories, explicit .ad.project.hcl manifests with .ad.ext.hcl attachments, malformed inputs, incomplete models, alternative candidates, named contexts, and unavailable external evidence under pinned language and stage contracts. No latency, memory, or availability SLA is claimed."
  cites       = [source.axiomatic_design_doc, source.readme]
}

workload "process_failure" {
  description = "Single-process CLI execution sharing OS memory, CPU time, file descriptors, and filesystem access. Out-of-memory conditions, concurrent file edits during reads, and OS I/O failures have no process-level isolation."
  cites       = source.axiomatic_design_doc
}

context "semantic_changes" {
  description = "Normal offline validation and HTML diagram generation under fixed language and stage contracts."
  workload    = workload.semantic_changes
  assumes     = [assumption.fixed_stage_contracts, assumption.read_only_downstream, assumption.invocation_local_state, assumption.fixed_expression_profile]
  excludes    = [context.process_failure]
  cites       = source.axiomatic_design_doc
}

context "process_failure" {
  description = "Operational failure conditions inside a single OS process where shared memory, filesystem, or I/O faults can affect multiple outcomes."
  workload    = workload.process_failure
  excludes    = [context.semantic_changes]
  cites       = source.axiomatic_design_doc
}

stakeholder "design_author" {
  role  = "Software or systems engineer authoring and revising .ad.hcl design models"
  cites = source.axiomatic_design_doc
}

stakeholder "reviewer" {
  role  = "Architect, systems engineer, quality lead, or auditor reviewing Axiomatic Design models and diagrams"
  cites = [source.axiomatic_design_doc, source.systems_plan]
}

stakeholder "ci_operator" {
  role  = "Continuous integration pipeline or automation caller using adhcl as a check gate"
  cites = source.axiomatic_design_doc
}

need "tool_identity" {
  statement   = "Identify the exact executable release version in reports and automation."
  why         = "Reports, generated diagrams, and CI logs require an exact tool identity."
  stakeholder = stakeholder.ci_operator
  origin      = "source"
  cites       = source.axiomatic_design_doc
}

need "detect_invalid_facts" {
  statement   = "Detect invalid RequirementsHCL syntax, schema violations, bad references, and path escapes before dependent analysis."
  why         = "Native HCL syntax alone does not establish language validity or safe containment."
  stakeholder = stakeholder.design_author
  origin      = "source"
  cites       = source.axiomatic_design_doc
}

need "qualified_ad_findings" {
  statement   = "Receive qualified Axiomatic Design findings without turning unknowns or missing support into independence claims."
  why         = "Reviewers must distinguish stated facts, structural deductions, unknowns, and unreviewed claims."
  stakeholder = stakeholder.reviewer
  origin      = "source"
  cites       = source.axiomatic_design_doc
}

need "reliable_status_and_locations" {
  statement   = "Receive stable source locations, complete independent findings, and reliable process exit codes."
  why         = "A failed operation or output write must fail automation and identify its exact cause."
  stakeholder = stakeholder.ci_operator
  origin      = "source"
  cites       = source.axiomatic_design_doc
}

need "visual_design_diagram" {
  statement   = "Generate one self-contained, accessible, interactive HTML design workbench from any assessed model to stdout or a file, matching validate findings for every operating context and highlighting change impact."
  why         = "Handwritten diagrams go out of date, and one page must serve readers who know Axiomatic Design and readers who do not: product people who ask what each need gets, engineers who ask what to build and what a change touches, and reviewers who read the matrices, the premises, and the findings."
  stakeholder = stakeholder.reviewer
  origin      = "source"
  cites       = [source.diagram_plan, source.workbench_plan, source.reader_sections, source.readme]
}

need "systems_engineering_views" {
  statement   = "Inspect six standard systems engineering diagrams (requirement diagram, functional decomposition tree, requirements traceability matrix, module structure, measures tree, and module junction) derived strictly from declared model links and assessed results, each explained in plain English."
  why         = "Systems engineers, testers, and reviewers use standard views (requirements, trees, and traceability) without translating Axiomatic Design terminology by hand."
  stakeholder = stakeholder.reviewer
  origin      = "source"
  cites       = [source.systems_plan, source.workbench_plan, source.readme]
}

constraint "go_native_hcl" {
  kind      = "technology"
  statement = "Implement in Go 1.26+ (toolchain go1.26.11) using only github.com/hashicorp/hcl/v2 and github.com/zclconf/go-cty as direct dependencies; assemble the page with stdlib html/template and embedded assets, and write the client script by hand without Mermaid, Graphviz, or external diagram or JavaScript libraries."
  origin    = "source"
  cites     = [source.axiomatic_design_doc, source.diagram_plan, source.workbench_plan, source.readme]
}

constraint "offline_read_only" {
  kind      = "security"
  statement = "Run strictly offline and read-only on model inputs. Never evaluate expressions, fetch URLs, download or execute plugins, probe deployed systems, or execute modeled flows."
  origin    = "source"
  cites     = source.axiomatic_design_doc
}

constraint "pinned_core_v1" {
  kind      = "compatibility"
  statement = "Conform to requirements_hcl/core/1 and the three standard owner contracts pinned at spec revision 01c50bf3d141624c8f541a4797f0224b7658d003, exposing exactly the version, validate, and diagram subcommands."
  origin    = "source"
  cites     = [source.spec_pin, source.readme]
}

constraint "self_contained_accessible_html" {
  kind      = "usability"
  statement = "Output one byte-deterministic, self-contained HTML page with zero network requests (the guide may link to reading that opens only when the reader selects it), a noscript notice (the workbench requires JavaScript and prints through its print stylesheet), context-escaped model strings including JSON-in-script escaping, keyboard navigation, WCAG 2.2 AA compliance (including 390 px reflow and 4.5:1 contrast), and plain-English fixed text."
  origin    = "source"
  cites     = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

constraint "no_derived_logic_in_presentation" {
  kind      = "architecture"
  statement = "Go derives every design fact: records, matrices, classifications, cycles, junction kinds, design orders, cell counts, build stages, one-influence trials, impacts, verified criteria, findings and counts, inherited needs, and hierarchy numbers. The client script only indexes, filters, searches, lays out geometry, and renders; it never invents links and never shows ? as 0."
  origin    = "source"
  cites     = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

constraint "not_sysml" {
  kind      = "scope"
  statement = "Systems engineering diagram names describe visual form only and do not claim SysML conformance or XMI interchange."
  origin    = "source"
  cites     = [source.systems_plan, source.readme]
}

assumption "fixed_stage_contracts" {
  statement = "The pinned language schema and inter-stage Go contracts remain fixed during a semantic-change analysis; changing a contract invalidates downstream zeros."
  status    = "to_validate"
  cites     = source.axiomatic_design_doc
}

assumption "read_only_downstream" {
  statement = "Downstream stages (selection, assessment, owners, delivery, diagram builder, and renderer) never mutate upstream facts or redefine upstream policy."
  status    = "to_validate"
  cites     = source.axiomatic_design_doc
}

assumption "invocation_local_state" {
  statement = "Each CLI invocation owns isolated in-memory state with no persistent cross-run assessment cache."
  status    = "to_validate"
  cites     = source.axiomatic_design_doc
}

assumption "fixed_expression_profile" {
  statement = "Core schema updates do not expand the restricted native HCL expression profile; expanding admitted syntax requires a new admission decision."
  status    = "to_validate"
  cites     = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# Level 0: Root FR and DP
# ---------------------------------------------------------------------------

fr "cli_execution" {
  alias      = "FR0"
  need       = [need.tool_identity, need.detect_invalid_facts, need.qualified_ad_findings, need.reliable_status_and_locations, need.visual_design_diagram, need.systems_engineering_views]
  statement  = "Provide traceable, offline CLI execution for release identity, model validation, and HTML design diagram generation."
  bounded_by = [constraint.go_native_hcl, constraint.offline_read_only, constraint.pinned_core_v1]
  cites      = [source.axiomatic_design_doc, source.diagram_plan]

  criterion "traceable_cli_result" {
    statement = "Every CLI invocation routes to version, validate, diagram, or help and returns exit code 0, 1, or 2 according to the command contract."
    metric    = "all CLI invocations match the documented command routing, stdout/stderr split, and exit code contract"
    op        = "=="
    value     = true
    under     = workload.semantic_changes
    origin    = "proposed"
    cites     = [source.axiomatic_design_doc, source.readme]
  }
}

dp "command_router" {
  alias          = "DP0"
  controls       = [fr.cli_execution]
  responsibility = "Parse CLI arguments with standard Go logic and explicitly route version, validate, diagram, and help invocations while owning process exit codes."
  decision       = "selected"
  why            = "Three commands with strict option rules need no third-party CLI framework."
  bounded_by     = [constraint.go_native_hcl, constraint.offline_read_only, constraint.pinned_core_v1]
  holds_if       = [assumption.fixed_stage_contracts, assumption.invocation_local_state]
  cites          = [source.axiomatic_design_doc, source.diagram_plan]
}

influence {
  from             = [dp.command_router]
  to               = fr.cli_execution
  effect           = "material"
  mechanism        = "The command router governs subcommand dispatch, usage rejection, and exit code translation for every invocation."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# Level 1: Children of DP0 (version, validate, diagram)
# ---------------------------------------------------------------------------

fr "report_version" {
  alias      = "FR1"
  parent     = dp.command_router
  need       = [need.tool_identity]
  statement  = "Report the release version (linker-injected, else the Go module version recorded at build time) or dev on stdout without accessing model files."
  bounded_by = [constraint.offline_read_only, constraint.pinned_core_v1]
  cites      = source.axiomatic_design_doc

  criterion "exact_version_line" {
    statement      = "adhcl version writes 'adhcl <VERSION>\\n' using main.buildVersion when injected, else the main module version from Go build information when it is not (devel), else dev, with zero model file access and exit code 0 (or 1 on write failure)."
    metric         = "version command prints exact resolved version line without filesystem reads and exits 0 on write success or 1 on write failure"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.cli_execution.criterion.traceable_cli_result
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

fr "validate_model" {
  alias      = "FR2"
  parent     = dp.command_router
  need       = [need.detect_invalid_facts, need.qualified_ad_findings, need.reliable_status_and_locations]
  statement  = "Validate one core file, immediate core directory, or explicit manifest and deliver a qualified text report with profile-governed exit status."
  bounded_by = [constraint.go_native_hcl, constraint.offline_read_only, constraint.pinned_core_v1]
  cites      = source.axiomatic_design_doc

  criterion "qualified_validation_report" {
    statement      = "adhcl validate reports every applicable finding, scope classification, owner outcome, stage status, and unresolved obligation under the selected profile with exit code 0, 1, or 2."
    metric         = "validate produces complete qualified text reports and exact exit status under both source and architecture profiles"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.cli_execution.criterion.traceable_cli_result
    origin         = "proposed"
    cites          = source.axiomatic_design_doc
  }
}

fr "generate_diagram" {
  alias      = "FR3"
  parent     = dp.command_router
  need       = [need.visual_design_diagram, need.systems_engineering_views]
  statement  = "Generate one deterministic, self-contained, accessible interactive HTML design workbench, with six systems engineering diagrams, from the same assessed snapshots as validate."
  bounded_by = [constraint.go_native_hcl, constraint.offline_read_only, constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  cites      = [source.diagram_plan, source.systems_plan, source.workbench_plan]

  criterion "faithful_html_diagram" {
    statement      = "adhcl diagram delivers a byte-deterministic, self-contained WCAG 2.2 AA HTML workbench whose findings, scopes, impacts, and six systems engineering diagrams match validate for every operating context, or writes the requested context's blocked diagnostics to stderr without modifying an existing output file."
    metric         = "diagram delivers a deterministic self-contained accessible workbench matching validate findings per operating context or preserves output file on blocked assessment"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.cli_execution.criterion.traceable_cli_result
    origin         = "proposed"
    cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
  }
}

state "build_version" {
  description = "Immutable tool release identifier: the -ldflags main.buildVersion value when injected, else the main module version embedded in Go build information (for example by go install module@version), defaulting to dev."
  cites       = source.axiomatic_design_doc
}

dp "version_handler" {
  alias          = "DP1"
  controls       = [fr.report_version]
  responsibility = "Resolve the tool version from the linker-injected buildVersion or the embedded Go build information and serve the dedicated version command handler without loading models."
  decision       = "selected"
  owns_state     = [state.build_version]
  bounded_by     = [constraint.offline_read_only]
  cites          = source.axiomatic_design_doc
}

dp "validation_pipeline" {
  alias          = "DP2"
  controls       = [fr.validate_model]
  responsibility = "Run a staged, read-only validation pipeline covering input admission, snapshot selection, core assessment, local attachment owners, and text report delivery."
  decision       = "selected"
  bounded_by     = [constraint.go_native_hcl, constraint.offline_read_only, constraint.pinned_core_v1]
  holds_if       = [assumption.fixed_stage_contracts, assumption.read_only_downstream, assumption.invocation_local_state]
  cites          = source.axiomatic_design_doc
}

dp "diagram_pipeline" {
  alias          = "DP3"
  controls       = [fr.generate_diagram]
  responsibility = "Run the diagram subcommand by parsing diagram arguments, running validate.Run once per operating context, building a pure JSON payload of records, per-context snapshots, and navigation presets, rendering it as one self-contained interactive workbench page, and atomically delivering HTML bytes."
  decision       = "selected"
  bounded_by     = [constraint.go_native_hcl, constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  holds_if       = [assumption.fixed_stage_contracts, assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.systems_plan, source.workbench_plan]
}

pv "pv_version_handler" {
  alias    = "PV1"
  realizes = [dp.version_handler]
  kind     = "go_handler"
  address  = "cmd/adhcl/main.go:buildVersion; cmd/adhcl/main.go:resolveVersion; internal/cli/cli.go:Run"
  note     = "Injected via -ldflags '-X main.buildVersion=<tag>', else read from debug.ReadBuildInfo Main.Version, and formatted as 'adhcl <version>\\n'."
  cites    = source.axiomatic_design_doc
}

# Level 1 coupling matrix (FR1, FR2, FR3 x DP1, DP2, DP3) -> decoupled: DP1, DP2, DP3

influence {
  from             = [dp.version_handler]
  to               = fr.report_version
  effect           = "material"
  mechanism        = "The resolved build version (injected buildVersion or embedded module version) and version handler directly determine the emitted version line."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.validation_pipeline]
  to               = fr.validate_model
  effect           = "material"
  mechanism        = "The staged validation pipeline governs parsing, resolution, assessment, owner checks, report composition, and exit status."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.diagram_pipeline]
  to               = fr.generate_diagram
  effect           = "material"
  mechanism        = "The diagram pipeline governs argument handling, per-context assessment, payload construction, workbench rendering, and atomic output delivery."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.version_handler]
  to               = fr.validate_model
  effect           = "material"
  mechanism        = "Every validation report header embeds the tool version from DP1, so a malformed or altered version changes report traceability."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.version_handler]
  to               = fr.generate_diagram
  effect           = "material"
  mechanism        = "Every generated workbench page embeds the tool version in the generator meta tag and the payload navigation data."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.validation_pipeline]
  to               = fr.generate_diagram
  effect           = "material"
  mechanism        = "Diagram generation directly consumes the validate.Run output of every operating context and its selected Snapshot, so validation findings and scopes determine workbench content and the requested context's blocked-assessment exit behavior."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from     = [dp.validation_pipeline, dp.diagram_pipeline]
  to       = fr.report_version
  effect   = "none"
  because  = "The version handler exits immediately after printing buildVersion without invoking validation or diagram packages or reading any model file."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.diagram_pipeline]
  to       = fr.validate_model
  effect   = "none"
  because  = "The validate command path does not import or call the diagram package, and diagram delivery is strictly read-only on validation contracts."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

# Process-failure context: shared-process failure effects remain unknown (no process isolation claimed).
influence {
  from  = [dp.validation_pipeline, dp.diagram_pipeline]
  to    = fr.report_version
  effect = "unknown"
  under  = workload.process_failure
  cites  = source.axiomatic_design_doc
}

expect "level1_decoupled_order" {
  scope          = dp.command_router
  classification = "decoupled"
  order          = [dp.version_handler, dp.validation_pipeline, dp.diagram_pipeline]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = [source.axiomatic_design_doc, source.diagram_plan]
}
