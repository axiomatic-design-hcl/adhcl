# Diagram branch decomposition (Level 2B: FR3.1-FR3.5 / DP3.1-DP3.5 and
# Level 3B: FR3.3.1-FR3.3.3 / DP3.3.1-DP3.3.3), sibling influence matrices,
# rejected alternatives, decisions, states, and process variables.

# ---------------------------------------------------------------------------
# States owned by diagram leaf DPs (outer stages and core view builders)
# ---------------------------------------------------------------------------

state "diagram_request" {
  description = "Parsed diagram CLI request holding input path, profile, candidate, context, tool version, and optional output file path."
  cites       = source.diagram_plan
}

state "bridged_result" {
  description = "Completed validate.Result with non-nil Snapshot handed to diagram construction, or blocked diagnostics routed to stderr."
  cites       = source.diagram_plan
}

state "core_view_model" {
  description = "Shared builder lookup indexes (hierarchy numbers, home-row anchors, effective needs, scopes, impacts) and plain view structs for Start, Business, Product, Architecture, Engineering, Risks, and Guide tabs."
  cites       = [source.diagram_plan, source.systems_plan]
}

state "trace_map_geometry" {
  description = "Deterministic integer-coordinate SVG trace map layout, default-selected impact DP, and per-DP highlight sets for the Trace and Impact tab."
  cites       = [source.diagram_plan, source.systems_plan]
}

state "rendered_html_bytes" {
  description = "Buffered, deterministic, self-contained HTML byte slice rendered from embedded templates, CSS, and non-computing client script."
  cites       = source.diagram_plan
}

state "delivered_diagram_output" {
  description = "Delivered HTML page on stdout or atomically replaced output file with preserved file permissions."
  cites       = source.diagram_plan
}

# ---------------------------------------------------------------------------
# Level 2B: Children of DP3 (diagram_pipeline)
# ---------------------------------------------------------------------------

fr "parse_diagram_request" {
  alias      = "FR3.1"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram]
  statement  = "Accept one valid diagram command line (including -o/--output, validation flags, and --) or return a usage error with exit code 2 without accessing files."
  bounded_by = [constraint.pinned_core_v1]
  cites      = source.diagram_plan

  criterion "valid_diagram_request_or_exit2" {
    statement      = "Valid diagram invocations parse into one cli.Request (supporting -o FILE, --output FILE, --output=FILE, --profile, --candidate, --context, and --); invalid forms, repeated flags, or validate -o exit 2 without reading files."
    metric         = "diagram argument parsing produces one exact Request for valid invocations and exit code 2 without I/O for invalid invocations"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = source.diagram_plan
  }
}

fr "bridge_validated_snapshot" {
  alias      = "FR3.2"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram]
  statement  = "Reuse the exact validate.Run assessment and exposed Snapshot for diagram building, writing blocked assessment diagnostics to stderr and exiting 1 without creating or altering the output file."
  bounded_by = [constraint.offline_read_only, constraint.no_derived_logic_in_presentation]
  cites      = source.diagram_plan

  criterion "shared_validation_assessment" {
    statement      = "Findings, scopes, and candidates fed to diagram.Build equal validate.Run for the same request; when Snapshot is nil, text diagnostics go to stderr, exit code is 1, and no output file is touched."
    metric         = "diagram uses identical validate.Run findings and Snapshot and gates blocked core assessments to stderr with exit code 1"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = source.diagram_plan
  }
}

fr "build_diagram_view_model" {
  alias      = "FR3.3"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram, need.systems_engineering_views]
  statement  = "Build a pure, deterministic presentation view model containing all reader tabs, record home rows, trace map, change impact sets, gaps, and all fourteen systems engineering diagrams strictly from declared and assessed facts."
  bounded_by = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  cites      = [source.diagram_plan, source.systems_plan]

  criterion "complete_pure_view_model" {
    statement      = "diagram.Build performs no I/O, maps every active record to one home row, marks absent block kinds as gaps, preserves ? unknowns, computes change impacts from the master matrix, and populates all fourteen systems engineering views."
    metric         = "pure diagram.Build derives deterministic complete Page structs covering all tabs, gaps, impacts, and D1-D14 views with zero undeclared links"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = [source.diagram_plan, source.systems_plan]
  }
}

fr "render_diagram_html" {
  alias      = "FR3.4"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram]
  statement  = "Render the complete view model into one deterministic, self-contained, context-escaped, WCAG 2.2 AA accessible HTML page with inline CSS and minimal non-computing JavaScript."
  bounded_by = [constraint.go_native_hcl, constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  cites      = [source.diagram_plan, source.systems_plan]

  criterion "self_contained_escaped_accessible_page" {
    statement      = "diagram.Render emits identical bytes for identical Page inputs with zero external network assets, context-escaped model text, WCAG 2.2 AA reflow at 390 px and 1280 px, >= 4.5:1 contrast, and full readability without JavaScript."
    metric         = "rendered HTML is byte-deterministic, self-contained, XSS-escaped, no-JS readable, and passes 390 px / 1280 px reflow and contrast checks"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = [source.diagram_plan, source.systems_plan]
  }
}

fr "deliver_diagram_bytes" {
  alias      = "FR3.5"
  parent     = dp.diagram_pipeline
  need       = [need.visual_design_diagram]
  statement  = "Deliver the complete rendered HTML bytes to stdout or atomically replace an existing output file while preserving file permissions and leaving existing files intact on error."
  bounded_by = [constraint.pinned_core_v1]
  cites      = source.diagram_plan

  criterion "atomic_buffered_delivery" {
    statement      = "Rendered HTML buffers completely before writing to stdout or a same-directory temp file renamed over FILE (preserving existing mode or using 0644); missing parent directories or write errors exit 1 and leave FILE unchanged."
    metric         = "buffered diagram sink delivers full bytes to stdout or atomically replaces FILE while preserving permissions and cleaning up on error"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.generate_diagram.criterion.faithful_html_diagram
    origin         = "proposed"
    cites          = source.diagram_plan
  }
}

dp "diagram_arg_parser" {
  alias          = "DP3.1"
  controls       = [fr.parse_diagram_request]
  responsibility = "Extend the standard-Go CLI argument grammar with a dedicated diagram flag table (-o/--output plus validation flags) and dispatch to runDiagram."
  decision       = "selected"
  owns_state     = [state.diagram_request]
  cites          = source.diagram_plan
}

dp "diagram_assessment_bridge" {
  alias          = "DP3.2"
  controls       = [fr.bridge_validated_snapshot]
  responsibility = "Invoke validate.Run from cmd/adhcl/diagram.go, gate on non-nil validate.Result.Snapshot, and route blocked results through report.Render to stderr."
  decision       = "selected"
  owns_state     = [state.bridged_result]
  reads_state    = [state.diagram_request, state.core_assessment, state.owner_assessments, state.composed_validation_result]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.diagram_plan
}

dp "diagram_view_builder" {
  alias          = "DP3.3"
  controls       = [fr.build_diagram_view_model]
  responsibility = "Compose pure view-model construction across core reader tabs, static SVG trace map layout, and the fourteen-diagram systems engineering subsystem."
  decision       = "selected"
  bounded_by     = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.systems_plan]
}

dp "embedded_html_renderer" {
  alias          = "DP3.4"
  controls       = [fr.render_diagram_html]
  responsibility = "Render diagram.Page through embedded html/template files (page.html.tmpl, tab_*.tmpl, se_*.tmpl) with inline page.css and non-computing page.js."
  decision       = "selected"
  owns_state     = [state.rendered_html_bytes]
  reads_state    = [state.core_view_model, state.trace_map_geometry, state.se_text_table, state.se_grid_primitives, state.se_layout_primitives, state.se_tab_index_state, state.se_d1_view, state.se_d2_view, state.se_d3_view, state.se_d4_view, state.se_d5_view, state.se_d6_view, state.se_d7_view, state.se_d8_view, state.se_d9_view, state.se_d10_view, state.se_d11_view, state.se_d12_view, state.se_d13_view, state.se_d14_view]
  bounded_by     = [constraint.go_native_hcl, constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.systems_plan]
}

dp "alt_external_js_renderer" {
  alias          = "DP3.4_ALT"
  controls       = [fr.render_diagram_html]
  responsibility = "Render diagrams client-side in the browser using an external JavaScript graph library such as Mermaid or Graphviz."
  decision       = "rejected"
  why            = "Rejected because client-side libraries add external dependencies or network loads, fail without JavaScript, and cannot guarantee byte-deterministic SVG or custom impact highlighting."
  cites          = [source.diagram_plan, source.systems_plan]
}

dp "buffered_diagram_sink" {
  alias          = "DP3.5"
  controls       = [fr.deliver_diagram_bytes]
  responsibility = "Write buffered HTML bytes to stdout or a same-directory temporary file with preserved mode followed by atomic os.Rename."
  decision       = "selected"
  owns_state     = [state.delivered_diagram_output]
  reads_state    = [state.diagram_request]
  cites          = source.diagram_plan
}

dp "alt_streaming_diagram_sink" {
  alias          = "DP3.5_ALT"
  controls       = [fr.deliver_diagram_bytes]
  responsibility = "Stream html/template output directly into the destination file handle without buffering."
  decision       = "rejected"
  why            = "Rejected because a template execution error midway through streaming corrupts or truncates an existing output file."
  cites          = source.diagram_plan
}

pv "pv_diagram_arg_parser" {
  alias    = "PV3.1"
  realizes = [dp.diagram_arg_parser]
  kind     = "go_package"
  address  = "internal/cli (arguments.go, cli.go)"
  cites    = source.diagram_plan
}

pv "pv_diagram_assessment_bridge" {
  alias    = "PV3.2"
  realizes = [dp.diagram_assessment_bridge]
  kind     = "go_file"
  address  = "cmd/adhcl/diagram.go:runDiagram; internal/validate/result.go:Result.Snapshot"
  cites    = source.diagram_plan
}

pv "pv_embedded_html_renderer" {
  alias    = "PV3.4"
  realizes = [dp.embedded_html_renderer]
  kind     = "go_templates_embed"
  address  = "internal/diagram/render.go; internal/diagram/assets (page.html.tmpl, page.css, page.js, tab_*.tmpl, se_*.tmpl)"
  cites    = [source.diagram_plan, source.systems_plan]
}

pv "pv_buffered_diagram_sink" {
  alias    = "PV3.5"
  realizes = [dp.buffered_diagram_sink]
  kind     = "go_file"
  address  = "cmd/adhcl/diagram_output.go:deliverDiagram"
  cites    = source.diagram_plan
}

decision "diagram_rendering_strategy" {
  addresses   = [fr.render_diagram_html]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.2.x offline CLI releases"
  selected    = "embedded_go_templates"
  provisional = true
  why         = "Embedded html/template with Go-computed static SVG preserves zero-network self-containment, automatic context escaping, no-JS readability, and byte determinism."
  cites       = [source.diagram_plan, source.systems_plan]

  candidate "embedded_go_templates" {
    dps = [dp.embedded_html_renderer]
    information {
      basis = "unknown"
    }
  }

  candidate "external_js_diagram_lib" {
    dps = [dp.alt_external_js_renderer]
    information {
      basis = "unknown"
    }
  }
}

decision "diagram_output_delivery" {
  addresses   = [fr.deliver_diagram_bytes]
  context     = context.semantic_changes
  workload    = workload.semantic_changes
  horizon     = "v0.2.x offline CLI releases"
  selected    = "buffered_atomic_replace"
  provisional = true
  why         = "Buffering complete HTML bytes and renaming a same-directory temp file prevents partial writes from corrupting an existing output file."
  cites       = source.diagram_plan

  candidate "buffered_atomic_replace" {
    dps = [dp.buffered_diagram_sink]
    information {
      basis = "unknown"
    }
  }

  candidate "direct_template_stream" {
    dps = [dp.alt_streaming_diagram_sink]
    information {
      basis = "unknown"
    }
  }
}

# Level 2B coupling matrix (FR3.1-FR3.5 x DP3.1-DP3.5) -> decoupled: DP3.1, DP3.2, DP3.3, DP3.4, DP3.5

influence {
  from             = [dp.diagram_arg_parser]
  to               = fr.parse_diagram_request
  effect           = "material"
  mechanism        = "The diagram flag grammar directly governs valid request construction and usage error rejection."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.diagram_assessment_bridge]
  to               = fr.bridge_validated_snapshot
  effect           = "material"
  mechanism        = "The diagram bridge invokes validate.Run, gates on non-nil Snapshot, and routes blocked diagnostics to stderr."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.diagram_view_builder]
  to               = fr.build_diagram_view_model
  effect           = "material"
  mechanism        = "Pure view-model builders directly determine the records, matrices, impacts, trace map, gaps, and SE views in Page."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.systems_plan]
}

influence {
  from             = [dp.embedded_html_renderer]
  to               = fr.render_diagram_html
  effect           = "material"
  mechanism        = "The embedded templates, CSS, and non-computing script control markup structure, escaping, accessibility, and determinism."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.buffered_diagram_sink]
  to               = fr.deliver_diagram_bytes
  effect           = "material"
  mechanism        = "The buffered sink controls stdout writes, temp-file creation, mode preservation, and atomic rename."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

# Off-diagonal material effects in Level 2B
influence {
  from             = [dp.diagram_arg_parser]
  to               = fr.bridge_validated_snapshot
  effect           = "material"
  mechanism        = "Parsed diagram arguments select the input path, profile, candidate, and context passed into validate.Run."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.diagram_assessment_bridge]
  to               = fr.build_diagram_view_model
  effect           = "material"
  mechanism        = "The bridged validate.Result and Snapshot supply all assessed data and graph records read by diagram.Build."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.diagram_view_builder]
  to               = fr.render_diagram_html
  effect           = "material"
  mechanism        = "Templates read every exported field of diagram.Page; adding or changing view-model fields requires matching template markup."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.diagram_arg_parser]
  to               = fr.deliver_diagram_bytes
  effect           = "material"
  mechanism        = "Parsed -o/--output arguments select whether bytes are written to stdout or atomically replaced at a file path."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

# Off-diagonal justified zeros in Level 2B
influence {
  from     = [dp.diagram_assessment_bridge, dp.diagram_view_builder, dp.embedded_html_renderer, dp.buffered_diagram_sink]
  to       = fr.parse_diagram_request
  effect   = "none"
  because  = "Argument parsing runs before validation, view building, rendering, or delivery and does not depend on downstream diagram packages."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.diagram_view_builder, dp.embedded_html_renderer, dp.buffered_diagram_sink]
  to       = fr.bridge_validated_snapshot
  effect   = "none"
  because  = "View construction, HTML rendering, and byte delivery receive a read-only validate.Result and cannot alter validation assessment or blocked-snapshot gating."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.diagram_arg_parser, dp.embedded_html_renderer, dp.buffered_diagram_sink]
  to       = fr.build_diagram_view_model
  effect   = "none"
  because  = "diagram.Build accepts only validate.Result (not raw CLI output flags), and neither the templates nor the byte sink compute or mutate view-model data."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.buffered_diagram_sink]
  to       = fr.render_diagram_html
  effect   = "none"
  because  = "diagram.Render accepts only a pure diagram.Page and io.Writer; CLI parsing, snapshot bridging, and output delivery do not change template rendering rules."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

influence {
  from     = [dp.diagram_assessment_bridge, dp.diagram_view_builder, dp.embedded_html_renderer]
  to       = fr.deliver_diagram_bytes
  effect   = "none"
  because  = "The buffered sink treats the rendered HTML as opaque bytes and does not inspect validation results, view-model structs, or template structure."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.diagram_plan
}

expect "level2b_diagram_decoupled" {
  scope          = dp.diagram_pipeline
  classification = "decoupled"
  order          = [dp.diagram_arg_parser, dp.diagram_assessment_bridge, dp.diagram_view_builder, dp.embedded_html_renderer, dp.buffered_diagram_sink]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = source.diagram_plan
}

# ---------------------------------------------------------------------------
# Level 3B: Children of DP3.3 (diagram_view_builder)
# ---------------------------------------------------------------------------

fr "build_core_tab_views" {
  alias      = "FR3.3.1"
  parent     = dp.diagram_view_builder
  need       = [need.visual_design_diagram]
  statement  = "Build shared builder indexes, hierarchy numbers, home-row anchors, record lists, sibling/master matrices, owner views, health/open/next-step summaries, and guide content for the core reader tabs."
  bounded_by = [constraint.no_derived_logic_in_presentation]
  cites      = [source.diagram_plan, source.systems_plan]

  criterion "complete_core_tab_views" {
    statement      = "Every declared record receives one home-row anchor, hierarchy numbers follow sibling-set order, matrices read cells via the assessment accessor, absent sections produce one gap tag, and open items surface the next step on the Start tab."
    metric         = "core tab view mappers deterministically populate Start, Business, Product, Architecture, Engineering, Risks, and Guide views from validate.Result with exact anchors and gap labels"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.build_diagram_view_model.criterion.complete_pure_view_model
    origin         = "proposed"
    cites          = [source.diagram_plan, source.systems_plan]
  }
}

fr "build_trace_map" {
  alias      = "FR3.3.2"
  parent     = dp.diagram_view_builder
  need       = [need.visual_design_diagram]
  statement  = "Lay out the deterministic five-column static SVG trace map and select the default per-DP change-impact view, drawing influence curves only for the selected DP with non-overlapping boxes."
  bounded_by = [constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  cites      = [source.diagram_plan, source.systems_plan]

  criterion "readable_deterministic_trace_map" {
    statement      = "Trace map places needs, leaf FRs, leaf DPs, modules/PVs, and scenarios at non-overlapping integer coordinates, attaches edges to box borders, and draws cross-influence edges only for the selected or default impact DP."
    metric         = "static SVG trace map has zero overlapping boxes, border-connected edges, deterministic coordinates, and single-DP influence filtering"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.build_diagram_view_model.criterion.complete_pure_view_model
    origin         = "proposed"
    cites          = [source.diagram_plan, source.systems_plan]
  }
}

fr "build_systems_diagrams" {
  alias      = "FR3.3.3"
  parent     = dp.diagram_view_builder
  need       = [need.systems_engineering_views]
  statement  = "Build all fourteen standard systems engineering diagrams (D1-D14), their plain-English explanations, accessible matrix/tree/graph primitives, and the Systems Engineering tab index from the same assessed snapshot and builder indexes."
  bounded_by = [constraint.no_derived_logic_in_presentation, constraint.not_sysml, constraint.self_contained_accessible_html]
  cites      = source.systems_plan

  criterion "complete_systems_engineering_views" {
    statement      = "All fourteen diagrams (D1-D14) build purely from declared links and assessment results, include plain-English What/How/Who explanations, split oversized grids without data loss, and link from one Systems Engineering tab index."
    metric         = "systems engineering subsystem builds all 14 explained, gap-aware views and tab index deterministically without undeclared links"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.build_diagram_view_model.criterion.complete_pure_view_model
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

dp "core_views_builder" {
  alias          = "DP3.3.1"
  controls       = [fr.build_core_tab_views]
  responsibility = "Initialize the shared builder lookup indexes (aliases, anchors, effective needs, hierarchy numbers, scopes, impacts) and map validate.Result into the core reader tab structs."
  decision       = "selected"
  owns_state     = [state.core_view_model]
  reads_state    = [state.build_version, state.bridged_result]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.systems_plan]
}

dp "trace_map_builder" {
  alias          = "DP3.3.2"
  controls       = [fr.build_trace_map]
  responsibility = "Compute integer-coordinate five-column SVG trace-map geometry and default impact selection from the master impact sets and effective needs."
  decision       = "selected"
  owns_state     = [state.trace_map_geometry]
  reads_state    = [state.core_view_model]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.diagram_plan, source.systems_plan]
}

dp "systems_diagrams_subsystem" {
  alias          = "DP3.3.3"
  controls       = [fr.build_systems_diagrams]
  responsibility = "Compose the fixed plain-English diagram catalog, accessible GridMatrix with size guard, tree and graph layout engines, fourteen independent SE diagram builders, and the Systems tab index."
  decision       = "selected"
  bounded_by     = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

pv "pv_core_views_builder" {
  alias    = "PV3.3.1"
  realizes = [dp.core_views_builder]
  kind     = "go_files"
  address  = "internal/diagram (build.go, lists.go, matrix.go, sections.go, facts.go, views.go, presentation.go)"
  cites    = [source.diagram_plan, source.systems_plan]
}

pv "pv_trace_map_builder" {
  alias    = "PV3.3.2"
  realizes = [dp.trace_map_builder]
  kind     = "go_file"
  address  = "internal/diagram/layout.go:buildTraceMap; internal/diagram/build.go:defaultImpact"
  cites    = [source.diagram_plan, source.systems_plan]
}

# Level 3B coupling matrix (FR3.3.1-FR3.3.3 x DP3.3.1-DP3.3.3) -> decoupled: DP3.3.1, DP3.3.2, DP3.3.3

influence {
  from             = [dp.core_views_builder]
  to               = fr.build_core_tab_views
  effect           = "material"
  mechanism        = "The core views builder directly constructs the builder indexes, home rows, matrices, lists, and health summaries."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.diagram_plan
}

influence {
  from             = [dp.trace_map_builder]
  to               = fr.build_trace_map
  effect           = "material"
  mechanism        = "The trace map layout algorithm directly determines box coordinates, curves, and default-impact edge selection."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.systems_plan]
}

influence {
  from             = [dp.systems_diagrams_subsystem]
  to               = fr.build_systems_diagrams
  effect           = "material"
  mechanism        = "The systems engineering subsystem directly builds all fourteen SE diagrams, explanations, layouts, and the Systems tab index."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.core_views_builder]
  to               = fr.build_trace_map
  effect           = "material"
  mechanism        = "The trace map reads effective needs, home-row anchors, and master impact sets indexed by the core views builder."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.diagram_plan, source.systems_plan]
}

influence {
  from             = [dp.core_views_builder]
  to               = fr.build_systems_diagrams
  effect           = "material"
  mechanism        = "The systems engineering subsystem reads shared builder indexes (numbers, anchors, effective needs, impacts, scopes) and page.Matrices (for D1) built by the core views builder."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from     = [dp.trace_map_builder, dp.systems_diagrams_subsystem]
  to       = fr.build_core_tab_views
  effect   = "none"
  because  = "Both the trace map and the systems engineering subsystem run after core view construction and never mutate core builder indexes or core tab views."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

influence {
  from     = [dp.systems_diagrams_subsystem]
  to       = fr.build_trace_map
  effect   = "none"
  because  = "buildTraceMap consumes only validate.Result, Impacts, effective needs, and DefaultImpact and never reads Page.Systems."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

influence {
  from     = [dp.trace_map_builder]
  to       = fr.build_systems_diagrams
  effect   = "none"
  because  = "b.systems(page) runs before buildTraceMap and does not read Page.Map or DefaultImpact."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.systems_plan
}

expect "level3b_diagram_views_decoupled" {
  scope          = dp.diagram_view_builder
  classification = "decoupled"
  order          = [dp.core_views_builder, dp.trace_map_builder, dp.systems_diagrams_subsystem]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = source.systems_plan
}
