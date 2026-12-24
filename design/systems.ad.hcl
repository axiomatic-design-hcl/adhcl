# Systems Engineering diagram subsystem of the workbench renderer (Level 4B:
# FR3.4.4.1-FR3.4.4.4 / DP3.4.4.1-DP3.4.4.4 and Level 5B: the six kept SE
# diagrams D4, D5, D6, D9, D13, and D14 as uncoupled leaf FRs and DPs), sibling
# matrices, states, and PVs. The subsystem runs in the embedded client script
# and reads only the embedded payload.

# ---------------------------------------------------------------------------
# States owned by the SE text catalog, layout engines, canvas, and the six
# diagram builders
# ---------------------------------------------------------------------------

state "se_text_table" {
  description = "Fixed plain-English catalog of What/How/Who explanations, which name the systems engineering term of each diagram, for the six kept diagrams, held in the embedded client script."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_layout_primitives" {
  description = "Pure integer-coordinate tree layout and laned box-and-edge graph layout primitives shared by the D4, D13, and D14 builders in the client script."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_canvas_state" {
  description = "Pan and zoom transform, fit-to-view state, and PNG export of the shared canvas that shows the active box-and-edge drawing."
  cites       = source.workbench_plan
}

state "se_d4_view" {
  description = "D4 Requirement Diagram drawing specification for the selected focus (coupled cycle, top-level branch, or single FR), with relation edges and stub boxes."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_d5_view" {
  description = "D5 Functional Decomposition Tree as the FR/DP zigzag from needs to process variables: the opened levels and the walk from a need to the selected part."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_d6_view" {
  description = "D6 Requirements Traceability Matrix (RTM) rows from requirement to code and check, the branch filter, and the CSV export rows."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_d9_view" {
  description = "D9 Module Structure Diagram drawing specification: containment boxes, declared dependency arrows, and the steps of one selected flow."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_d13_view" {
  description = "D13 Measures Tree criterion allocated_from hierarchy drawing specification."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_d14_view" {
  description = "D14 Module Junction Diagram S/C/F/? scope composition drawing specification."
  cites       = [source.systems_plan, source.workbench_plan]
}

# ---------------------------------------------------------------------------
# Level 4B: Children of DP3.4.4 (systems_diagrams_subsystem)
# ---------------------------------------------------------------------------

fr "se_diagram_explanations" {
  alias      = "FR3.4.4.1"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Provide fixed plain-English What, How, and Who descriptions for the six systems engineering diagrams."
  bounded_by = [constraint.not_sysml]
  cites      = [source.axiomatic_design_doc, source.systems_plan, source.workbench_plan]

  criterion "complete_six_about_entries" {
    statement      = "Each of the six kept diagrams (requirement diagram, functional decomposition tree, requirements traceability matrix, module structure, measures tree, and module junction) has non-empty What, How, and Who plain-English paragraphs, and no text claims SysML conformance."
    metric         = "count of the six kept diagrams with complete What, How, and Who plain-English entries"
    op             = "=="
    value          = 6
    unit           = "diagrams"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "se_geometric_layouts" {
  alias      = "FR3.4.4.2"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Compute deterministic integer-coordinate tree and laned box-and-edge graph layouts with zero overlapping boxes and every edge terminating on its two box borders."
  bounded_by = [constraint.go_native_hcl, constraint.self_contained_accessible_html]
  cites      = [source.axiomatic_design_doc, source.systems_plan, source.workbench_plan]

  criterion "non_overlapping_connected_geometry" {
    statement      = "Both the tree and the graph layout produce deterministic integer coordinates with zero overlapping node bounding boxes and every edge anchored on its source and target box borders."
    metric         = "count of overlapping boxes or disconnected edge endpoints produced by the tree and graph layouts"
    op             = "=="
    value          = 0
    unit           = "geometry_defects"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "se_diagram_views" {
  alias      = "FR3.4.4.3"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Build the six kept systems engineering diagrams (requirement diagram, functional decomposition tree, requirements traceability matrix, module structure, measures tree, and module junction) solely from the payload's declared records and Go-derived facts, retaining ? unknowns and gap cards."
  bounded_by = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  cites      = [source.axiomatic_design_doc, source.systems_plan, source.workbench_plan]

  criterion "six_faithful_se_views" {
    statement      = "All six SE diagram builders emit only links declared in the payload and facts derived by Go, never show ? as 0, and emit a gap card when source data is absent."
    metric         = "count of independent SE diagram views built strictly from declared payload facts"
    op             = "=="
    value          = 6
    unit           = "diagrams"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "se_diagram_canvas" {
  alias      = "FR3.4.4.4"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Give each of the six diagrams its own tab with its explanation, and present the box-and-edge drawings (D4, D13, and D14) on one shared canvas with pan, zoom, fit-to-view, keyboard operation, and PNG export, showing a gap card for a diagram without source data."
  bounded_by = [constraint.self_contained_accessible_html]
  cites      = [source.systems_plan, source.workbench_plan, source.reader_sections]

  criterion "usable_diagram_canvas" {
    statement      = "Each of the six diagrams is one tab reachable by keyboard; the canvas pans and zooms by pointer and by keyboard, fits the drawing to the viewport, and exports the visible drawing as a PNG with no network request; a diagram that lacks source data shows one gap card or offers no tab."
    metric         = "count of SE diagram tabs reachable by keyboard, with pan, zoom, fit-to-view, and PNG export working on every canvas drawing"
    op             = "=="
    value          = 6
    unit           = "tabs"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

dp "se_text_catalog" {
  alias          = "DP3.4.4.1"
  controls       = [fr.se_diagram_explanations]
  responsibility = "Hold all fixed plain-English diagram explanations for the six kept diagrams in one table in the embedded client script."
  decision       = "selected"
  owns_state     = [state.se_text_table]
  cites          = [source.axiomatic_design_doc, source.systems_plan, source.workbench_plan]
}

dp "se_layout_engines" {
  alias          = "DP3.4.4.2"
  controls       = [fr.se_geometric_layouts]
  responsibility = "Provide two model-free pure integer layout functions, a tree layout and a laned graph layout, with one fixed box size and spacing, in the embedded client script."
  decision       = "selected"
  owns_state     = [state.se_layout_primitives]
  cites          = [source.axiomatic_design_doc, source.systems_plan, source.workbench_plan]
}

dp "se_diagram_builders" {
  alias          = "DP3.4.4.3"
  controls       = [fr.se_diagram_views]
  responsibility = "Organize six independent pure diagram builder functions (D4, D5, D6, D9, D13, D14) that each read the embedded payload without reading each other's output."
  decision       = "selected"
  bounded_by     = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.axiomatic_design_doc, source.systems_plan, source.workbench_plan]
}

dp "se_canvas_controller" {
  alias          = "DP3.4.4.4"
  controls       = [fr.se_diagram_canvas]
  responsibility = "Own the tab registration and explanation block of the six diagrams, the shared pan/zoom canvas viewport, fit-to-view, keyboard equivalents, gap cards, and PNG export of the drawing specifications built by the diagram builders."
  decision       = "selected"
  owns_state     = [state.se_canvas_state]
  reads_state    = [state.se_text_table, state.se_layout_primitives, state.se_d4_view, state.se_d5_view, state.se_d6_view, state.se_d9_view, state.se_d13_view, state.se_d14_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_text_catalog" {
  alias    = "PV3.4.4.1"
  realizes = [dp.se_text_catalog]
  kind     = "js_file"
  address  = "internal/diagram/assets/js/sediagrams.js:ABOUT"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_layout_engines" {
  alias    = "PV3.4.4.2"
  realizes = [dp.se_layout_engines]
  kind     = "js_file"
  address  = "internal/diagram/assets/js/canvas.js:layoutTree,layoutLanes"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_canvas_controller" {
  alias    = "PV3.4.4.4"
  realizes = [dp.se_canvas_controller]
  kind     = "js_file"
  address  = "internal/diagram/assets/js/canvas.js:canvasView,wireCanvas,fitCanvas,markCanvas,exportPng; internal/diagram/assets/js/sediagrams.js:about"
  cites    = [source.systems_plan, source.workbench_plan]
}

# Level 4B coupling matrix (FR3.4.4.1-FR3.4.4.4 x DP3.4.4.1-DP3.4.4.4) -> decoupled:
# DP3.4.4.1, DP3.4.4.2, DP3.4.4.3, DP3.4.4.4

influence {
  from             = [dp.se_text_catalog]
  to               = fr.se_diagram_explanations
  effect           = "material"
  mechanism        = "The fixed text catalog directly supplies every diagram's What, How, and Who descriptions."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_layout_engines]
  to               = fr.se_geometric_layouts
  effect           = "material"
  mechanism        = "The tree and graph layout functions directly compute box placement and border-anchored edge curves."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_diagram_builders]
  to               = fr.se_diagram_views
  effect           = "material"
  mechanism        = "The six pure diagram builders directly determine the contents, gaps, and relation marks of D4, D5, D6, D9, D13, and D14."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_canvas_controller]
  to               = fr.se_diagram_canvas
  effect           = "material"
  mechanism        = "The canvas controller directly governs the diagram tabs, their explanation blocks, pan and zoom, fit-to-view, keyboard operation, gap cards, and PNG export."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.se_layout_engines]
  to               = fr.se_diagram_views
  effect           = "material"
  mechanism        = "The graph and tree diagram builders (D4, D13, and D14) rely on the layout functions to position boxes and route edges; D5, D6, and D9 place their own rows and boxes."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_text_catalog]
  to               = fr.se_diagram_canvas
  effect           = "material"
  mechanism        = "Each diagram tab shows the diagram's What, How, and Who text above the drawing."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.se_layout_engines]
  to               = fr.se_diagram_canvas
  effect           = "material"
  mechanism        = "Fit-to-view scaling, centering, and the exported PNG size derive from the width and height produced by the layout functions."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.se_diagram_builders]
  to               = fr.se_diagram_canvas
  effect           = "material"
  mechanism        = "The canvas draws each builder's drawing specification and decides which diagrams get a gap card from the builders' data availability."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

# Justified zeros in Level 4B
influence {
  from     = [dp.se_layout_engines, dp.se_diagram_builders, dp.se_canvas_controller]
  to       = fr.se_diagram_explanations
  effect   = "none"
  because  = "The text catalog is a static table of plain-English text with no dependency on layouts, builders, or the canvas."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.systems_plan
}

influence {
  from     = [dp.se_text_catalog, dp.se_diagram_builders, dp.se_canvas_controller]
  to       = fr.se_geometric_layouts
  effect   = "none"
  because  = "The layout functions are model-free pure geometry engines that take abstract nodes and edges, independent of prose, specific builders, and the canvas."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.systems_plan
}

influence {
  from     = [dp.se_text_catalog, dp.se_canvas_controller]
  to       = fr.se_diagram_views
  effect   = "none"
  because  = "The builders derive only payload-based drawing specifications and do not read the prose catalog; the canvas consumes their output after they finish and never feeds back."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.workbench_plan
}

expect "level4b_systems_decoupled" {
  scope          = dp.systems_diagrams_subsystem
  classification = "decoupled"
  order          = [dp.se_text_catalog, dp.se_layout_engines, dp.se_diagram_builders, dp.se_canvas_controller]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = [source.systems_plan, source.workbench_plan]
}

# ---------------------------------------------------------------------------
# Level 5B: The six kept SE diagrams as an uncoupled sibling set inside
# DP3.4.4.3
# ---------------------------------------------------------------------------

fr "se_d4_requirement_diagram" {
  alias     = "FR_D4"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build the D4 Requirement Diagram for a selected focus (the coupled cycle when one exists, one top-level branch, or a single FR) showing trace, deriveReqt, refine, satisfy, verify, and bounded_by relations."
  cites     = [source.systems_plan, source.workbench_plan]

  criterion "d4_declared_requirement_arrows" {
    statement      = "Every arrow in D4 comes from a typed reference or an inherited need delivered in the payload, the coupled-cycle focus exists only when the active snapshot reports a cycle, missing needs, criteria, DPs, and checks appear as stub boxes, and boxes do not overlap."
    metric         = "D4 renders non-overlapping requirement graphs for each focus preset with zero invented links"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.six_faithful_se_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "se_d5_decomposition_tree" {
  alias     = "FR_D5"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build the D5 Functional Decomposition Tree as the zigzag of the method: needs, FRs, DPs, and process variables side by side, level by level, with the walk from a need down to the selected part."
  cites     = [source.systems_plan, source.workbench_plan, source.reader_sections]

  criterion "d5_mirrored_zigzag_tree" {
    statement      = "D5 contains exactly the active FRs and DPs of the opened levels in the design order of the active snapshot, pairs each FR with the DP that controls it, opens a level only from the DP that owns it, names an FR without a DP as a gap, and draws no arrow that the payload does not declare."
    metric         = "D5 zigzag rows match the active FRs and DPs of the payload in snapshot order with zero invented arrows"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.six_faithful_se_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "se_d6_rtm" {
  alias     = "FR_D6"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build the D6 Requirements Traceability Matrix (RTM) with one row per active design parameter that traces from its requirement to the module, the place in the code, and the scenarios that check it, and a CSV export with one row per acceptance criterion (plus criterion-less FRs) from stakeholder and need to check."
  cites     = [source.systems_plan, source.workbench_plan, source.reader_sections]

  criterion "d6_criterion_traceability" {
    statement      = "D6 shows every active DP with the FRs it controls, its realizing modules and PVs, and the scenarios that verify its criteria, says Not written where the model names none, and counts the criteria without a check; its CSV export holds one row per criterion plus one row per FR lacking criteria for the shown branch."
    metric         = "D6 covers every active DP and its FRs with exact upstream and downstream links, honest gap labels, and a CSV export that covers every criterion of the shown FRs"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.six_faithful_se_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "se_d9_module_structure" {
  alias     = "FR_D9"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build the D9 Module Structure Diagram rendering composite modules as containment boxes, declared dependencies as arrows, and a selected flow as numbered steps, with the contract of the selected module beside it, without inventing port connectors."
  cites     = [source.systems_plan, source.workbench_plan, source.reader_sections]

  criterion "d9_exact_module_containment" {
    statement      = "D9 draws one box per composite module around the modules of its contains and within relations, one arrow per declared dependency (an arrow that a longer path implies appears when its module is selected), and infers no edge from free-text inputs or outputs; the reading panel lists the contract fields that the model writes."
    metric         = "D9 boxes and arrows exactly reflect declared module containment, dependencies, and flow steps without inferred connectors"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.six_faithful_se_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "se_d13_measures_tree" {
  alias     = "FR_D13"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build the D13 Measures Tree rendering the criteria that apply in the active context as allocation hierarchies from criterion.allocated_from, tagging qualitative criteria as Not measurable and marking criteria without a check."
  cites     = [source.systems_plan, source.workbench_plan]

  criterion "d13_exact_allocation_tree" {
    statement      = "Every edge between criteria in D13 equals one criterion.allocated_from reference, a criterion without one hangs under the FR that declares it, operational criteria format exact predicates, qualitative criteria show the Not measurable tag, and a criterion is marked as without a check exactly when the active snapshot does not verify it."
    metric         = "D13 tree exactly reflects criterion.allocated_from links, predicate vs qualitative tags, and the verified criteria of the active snapshot"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.six_faithful_se_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

fr "se_d14_module_junction" {
  alias     = "FR_D14"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build the D14 Module Junction Diagram showing the S, C, F, or ? junction that Go derived for each assessed scope, together with the junction table."
  cites     = [source.systems_plan, source.workbench_plan]

  criterion "d14_classification_derived_junctions" {
    statement      = "D14 displays the junction kind delivered in the payload for every assessed scope (uncoupled->S, decoupled->C, coupled->F, unresolved->?), links unresolved scopes to their matrix, and computes no junction kind in the client."
    metric         = "D14 drawing and table show S/C/F/? exactly as delivered in the payload without client-side derivation"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.six_faithful_se_views
    origin         = "proposed"
    cites          = [source.systems_plan, source.workbench_plan]
  }
}

# Six leaf DPs (builders for D4, D5, D6, D9, D13, D14)

dp "se_d4_requirement_builder" {
  alias          = "DP_D4"
  controls       = [fr.se_d4_requirement_diagram]
  responsibility = "Build the requirement graph and its relation edges for the selected focus (the cycle of a snapshot scope, a branch preset, or one FR) from payload records and verified criteria using the graph layout."
  decision       = "selected"
  owns_state     = [state.se_d4_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d5_decomposition_builder" {
  alias          = "DP_D5"
  controls       = [fr.se_d5_decomposition_tree]
  responsibility = "Build the zigzag rows of the opened levels and the walk to the selected part from payload records and the snapshot order, with rows and arrows placed by the page grid."
  decision       = "selected"
  owns_state     = [state.se_d5_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d6_rtm_builder" {
  alias          = "DP_D6"
  controls       = [fr.se_d6_rtm]
  responsibility = "Build the requirement-to-code table and its criterion-level CSV rows from payload records and verified-criteria facts."
  decision       = "selected"
  owns_state     = [state.se_d6_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d9_module_structure_builder" {
  alias          = "DP_D9"
  controls       = [fr.se_d9_module_structure]
  responsibility = "Build the module drawing from payload module and flow records: one lane per composite module and one layer per longest dependency chain."
  decision       = "selected"
  owns_state     = [state.se_d9_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d13_measures_tree_builder" {
  alias          = "DP_D13"
  controls       = [fr.se_d13_measures_tree]
  responsibility = "Build the criterion allocation measures tree from the payload criteria that apply in the active snapshot and its verified criteria, using the tree layout."
  decision       = "selected"
  owns_state     = [state.se_d13_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d14_junction_builder" {
  alias          = "DP_D14"
  controls       = [fr.se_d14_module_junction]
  responsibility = "Lay out the Go-derived S/C/F/? scope junctions of the active snapshot as graph drawings and a table using the graph layout."
  decision       = "selected"
  owns_state     = [state.se_d14_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

# Process variables for the six kept diagrams (one PV per leaf DP)

pv "pv_se_d4_requirement" {
  alias    = "PV_D4"
  realizes = [dp.se_d4_requirement_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/js/sediagrams.js:requirementDrawing"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d5_decomposition" {
  alias    = "PV_D5"
  realizes = [dp.se_d5_decomposition_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/js/zigzag.js"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d6_rtm" {
  alias    = "PV_D6"
  realizes = [dp.se_d6_rtm_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/js/trace.js:traceCsv"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d9_module_structure" {
  alias    = "PV_D9"
  realizes = [dp.se_d9_module_structure_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/js/modules.js"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d13_measures_tree" {
  alias    = "PV_D13"
  realizes = [dp.se_d13_measures_tree_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/js/sediagrams.js:measuresDrawing"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d14_junction" {
  alias    = "PV_D14"
  realizes = [dp.se_d14_junction_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/js/sediagrams.js:junctionDrawing"
  cites    = [source.systems_plan, source.workbench_plan]
}

# Level 5B coupling matrix: six diagonal material influences + scoped default zero -> UNCOUPLED

cells "se_builders_unlisted_zero" {
  scope    = dp.se_diagram_builders
  unlisted = "none"
  because  = "Each of the six SE diagram builders reads only the embedded payload through the shell's indexes and text parts, the selection and the shared branch filter of the shell, and the shared layout functions; no builder reads or mutates another builder's output."
  cites    = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d4_requirement_builder]
  to               = fr.se_d4_requirement_diagram
  effect           = "material"
  mechanism        = "requirementDrawing extracts typed requirement links, inherited needs, focus presets, gap stubs, and the laned drawing."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d5_decomposition_builder]
  to               = fr.se_d5_decomposition_tree
  effect           = "material"
  mechanism        = "The zigzag builder decides which levels, pairs, arrows, and walk the tree shows."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d6_rtm_builder]
  to               = fr.se_d6_rtm
  effect           = "material"
  mechanism        = "The trace builder projects every active DP into a requirement-to-check row and every acceptance criterion and criterion-less FR into a CSV row."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d9_module_structure_builder]
  to               = fr.se_d9_module_structure
  effect           = "material"
  mechanism        = "The module builder decides the containment boxes, the dependency arrows, and the numbered flow steps."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d13_measures_tree_builder]
  to               = fr.se_d13_measures_tree
  effect           = "material"
  mechanism        = "measuresDrawing constructs the criterion allocated_from hierarchy with predicate, qualitative, and missing-check tags."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d14_junction_builder]
  to               = fr.se_d14_module_junction
  effect           = "material"
  mechanism        = "junctionDrawing lays out the payload's S/C/F/? junction kinds as scope drawings, and the junctions view adds the junction table."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

expect "level5b_se_builders_uncoupled" {
  scope          = dp.se_diagram_builders
  classification = "uncoupled"
  basis          = "source"
  under          = workload.semantic_changes
  cites          = [source.axiomatic_design_doc, source.systems_plan, source.workbench_plan]
}
