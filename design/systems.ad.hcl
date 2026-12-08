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
  description = "Fixed plain-English catalog of What/How/Who explanations and SE glossary terms for the six kept diagrams, held in the embedded client script."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_layout_primitives" {
  description = "Pure integer-coordinate tree layout and laned box-and-edge graph layout primitives shared by the SE diagram builders in the client script."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_canvas_state" {
  description = "Active SE diagram tab, pan and zoom transform, fit-to-view state, and PNG export of the shared diagram canvas."
  cites       = source.workbench_plan
}

state "se_d4_view" {
  description = "D4 Requirement Diagram drawing specification for the selected focus (coupled cycle, top-level branch, or single FR), with relation edges and stub boxes."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_d5_view" {
  description = "D5 Functional Decomposition Tree mirrored FR/DP zigzag drawing specification with scope classification badges and inactive DPs."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_d6_view" {
  description = "D6 Requirements Traceability Matrix (RTM) criterion-level traceability rows, full-chain counts, and the CSV export rows."
  cites       = [source.systems_plan, source.workbench_plan]
}

state "se_d9_view" {
  description = "D9 Module Structure Diagram containment tree drawing specification with contract compartments."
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
  statement  = "Provide fixed plain-English What, How, and Who descriptions and glossary definitions for the six systems engineering diagrams."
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
  statement  = "Present the six diagrams through segmented tabs and one shared canvas with pan, zoom, fit-to-view, keyboard operation, and PNG export, showing a gap card for a diagram without source data."
  bounded_by = [constraint.self_contained_accessible_html]
  cites      = [source.systems_plan, source.workbench_plan]

  criterion "usable_diagram_canvas" {
    statement      = "The SE view lists exactly six segmented tabs; the canvas pans and zooms by pointer and by keyboard, fits the drawing to the viewport, exports the visible drawing as a PNG with no network request, and shows one gap card per diagram that lacks source data."
    metric         = "count of segmented SE diagram tabs reachable by keyboard with pan, zoom, fit-to-view, and PNG export working"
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
  responsibility = "Hold all fixed plain-English diagram explanations and SE glossary definitions for the six kept diagrams in one table in the embedded client script."
  decision       = "selected"
  owns_state     = [state.se_text_table]
  cites          = [source.axiomatic_design_doc, source.systems_plan, source.workbench_plan]
}

dp "se_layout_engines" {
  alias          = "DP3.4.4.2"
  controls       = [fr.se_geometric_layouts]
  responsibility = "Provide two model-free pure integer layout functions, a tree layout and a laned graph layout, reusing text wrapping and box dimensions, in the embedded client script."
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
  responsibility = "Own the segmented SE tab strip, the shared pan/zoom canvas viewport, fit-to-view, keyboard equivalents, gap cards, and PNG export of the drawing specifications built by the diagram builders."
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
  address  = "internal/diagram/assets/workbench.js (SE diagram explanation catalog)"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_layout_engines" {
  alias    = "PV3.4.4.2"
  realizes = [dp.se_layout_engines]
  kind     = "js_file"
  address  = "internal/diagram/assets/workbench.js:layoutTree (tree and laned graph layout helpers)"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_canvas_controller" {
  alias    = "PV3.4.4.4"
  realizes = [dp.se_canvas_controller]
  kind     = "js_file"
  address  = "internal/diagram/assets/workbench.js:renderSeDiagrams,wrapInteractiveCanvas,wireCanvasViewport,fitCanvas,exportCanvasPng"
  cites    = [source.systems_plan, source.workbench_plan]
}

# Level 4B coupling matrix (FR3.4.4.1-FR3.4.4.4 x DP3.4.4.1-DP3.4.4.4) -> decoupled:
# DP3.4.4.1, DP3.4.4.2, DP3.4.4.3, DP3.4.4.4

influence {
  from             = [dp.se_text_catalog]
  to               = fr.se_diagram_explanations
  effect           = "material"
  mechanism        = "The fixed text catalog directly supplies every diagram's What, How, and Who descriptions and glossary entries."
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
  mechanism        = "The canvas controller directly governs the segmented tabs, pan and zoom, fit-to-view, keyboard operation, gap cards, and PNG export."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.workbench_plan
}

influence {
  from             = [dp.se_layout_engines]
  to               = fr.se_diagram_views
  effect           = "material"
  mechanism        = "The graph and tree diagram builders (D4, D5, D9, D13, D14) rely on the layout functions to position boxes and route edges."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_text_catalog]
  to               = fr.se_diagram_canvas
  effect           = "material"
  mechanism        = "The canvas shows each diagram's What, How, and Who text and the glossary beside the drawing."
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
  because  = "The text catalog is a static table of plain-English text and glossary terms with no dependency on layouts, builders, or the canvas."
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
    statement      = "Every arrow in D4 comes from a typed reference or an inherited need delivered in the payload, the coupled-cycle focus exists only when the payload reports a cycle, missing criteria/DPs/scenarios appear as stub boxes, and boxes do not overlap."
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
  statement = "Build the D5 Functional Decomposition Tree displaying mirrored FR and DP hierarchies, zigzag arrows, scope classification badges, and inactive DPs."
  cites     = [source.systems_plan, source.workbench_plan]

  criterion "d5_mirrored_zigzag_tree" {
    statement      = "D5 contains the exact hierarchy IDs and Go-derived hierarchy numbers of the payload in sibling-set order, showing inactive DPs dashed without children."
    metric         = "D5 mirrored FR/DP tree matches the payload hierarchy numbers and inactive DP markings"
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
  statement = "Build the D6 Requirements Traceability Matrix (RTM) with one row per acceptance criterion (plus criterion-less FRs) tracing from stakeholder and need through FR, DP, module, PV, scenario, and evidence, with a CSV export of the rows."
  cites     = [source.systems_plan, source.workbench_plan]

  criterion "d6_criterion_traceability" {
    statement      = "D6 emits one row per criterion plus one row per FR lacking criteria, traces leaf realizing modules/PVs, marks unlinked evidence as No recorded result, and its CSV export contains exactly the displayed rows."
    metric         = "D6 covers every active criterion and criterion-less FR with exact upstream/downstream links, honest missing-evidence labels, and a CSV export equal to the table"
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
  statement = "Build the D9 Module Structure Diagram rendering composite containment trees with contract compartments without inventing port connectors."
  cites     = [source.systems_plan, source.workbench_plan]

  criterion "d9_exact_module_containment" {
    statement      = "D9 draws one composition edge per module.contains/within relation, displays contract compartments with Not in source gaps where omitted, and infers no edges from free-text inputs/outputs."
    metric         = "D9 containment tree exactly reflects module containment and declared contract compartments without inferred connectors"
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
  statement = "Build the D13 Measures Tree rendering criterion allocation hierarchies from criterion.allocated_from, tagging qualitative criteria as Not measurable."
  cites     = [source.systems_plan, source.workbench_plan]

  criterion "d13_exact_allocation_tree" {
    statement      = "Every edge in D13 equals one criterion.allocated_from reference, operational criteria format exact predicates, and qualitative criteria show the Not measurable tag."
    metric         = "D13 tree exactly reflects criterion.allocated_from links and predicate vs qualitative tags"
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
  responsibility = "Build the requirement graph for the selected focus preset and its relation edges from payload records using the graph layout."
  decision       = "selected"
  owns_state     = [state.se_d4_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d5_decomposition_builder" {
  alias          = "DP_D5"
  controls       = [fr.se_d5_decomposition_tree]
  responsibility = "Build the mirrored FR/DP zigzag functional decomposition tree from payload hierarchy numbers and scope classifications using the tree layout."
  decision       = "selected"
  owns_state     = [state.se_d5_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d6_rtm_builder" {
  alias          = "DP_D6"
  controls       = [fr.se_d6_rtm]
  responsibility = "Build the criterion-level Requirements Traceability Matrix table and its CSV rows from payload records and verified-criteria facts."
  decision       = "selected"
  owns_state     = [state.se_d6_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d9_module_structure_builder" {
  alias          = "DP_D9"
  controls       = [fr.se_d9_module_structure]
  responsibility = "Build the composite module containment tree with contract compartments from payload module records using the tree layout."
  decision       = "selected"
  owns_state     = [state.se_d9_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.systems_plan, source.workbench_plan]
}

dp "se_d13_measures_tree_builder" {
  alias          = "DP_D13"
  controls       = [fr.se_d13_measures_tree]
  responsibility = "Build the criterion allocation measures tree from payload criteria using the tree layout."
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
  address  = "internal/diagram/assets/workbench.js:buildRequirementDiagramSvg"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d5_decomposition" {
  alias    = "PV_D5"
  realizes = [dp.se_d5_decomposition_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/workbench.js:buildFunctionalDecompTree"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d6_rtm" {
  alias    = "PV_D6"
  realizes = [dp.se_d6_rtm_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/workbench.js:renderRtmTable,exportRtmCsv"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d9_module_structure" {
  alias    = "PV_D9"
  realizes = [dp.se_d9_module_structure_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/workbench.js:buildModuleStructureSvg"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d13_measures_tree" {
  alias    = "PV_D13"
  realizes = [dp.se_d13_measures_tree_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/workbench.js:buildMeasuresTree"
  cites    = [source.systems_plan, source.workbench_plan]
}

pv "pv_se_d14_junction" {
  alias    = "PV_D14"
  realizes = [dp.se_d14_junction_builder]
  kind     = "js_function"
  address  = "internal/diagram/assets/workbench.js:buildJunctionDiagram"
  cites    = [source.systems_plan, source.workbench_plan]
}

# Level 5B coupling matrix: six diagonal material influences + scoped default zero -> UNCOUPLED

cells "se_builders_unlisted_zero" {
  scope    = dp.se_diagram_builders
  unlisted = "none"
  because  = "Each of the six SE diagram builders is a pure function reading only the embedded payload and the shared layout functions; no builder reads or mutates another builder's output."
  cites    = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d4_requirement_builder]
  to               = fr.se_d4_requirement_diagram
  effect           = "material"
  mechanism        = "buildRequirementDiagramSvg extracts typed requirement links, inherited needs, focus presets, gap stubs, and the laned drawing."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d5_decomposition_builder]
  to               = fr.se_d5_decomposition_tree
  effect           = "material"
  mechanism        = "buildFunctionalDecompTree builds the mirrored FR/DP zigzag tree with badges and inactive markings."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d6_rtm_builder]
  to               = fr.se_d6_rtm
  effect           = "material"
  mechanism        = "renderRtmTable projects every acceptance criterion and criterion-less FR into need-to-evidence traceability rows and the CSV export."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d9_module_structure_builder]
  to               = fr.se_d9_module_structure
  effect           = "material"
  mechanism        = "buildModuleStructureSvg builds the composite containment tree with contract compartments."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d13_measures_tree_builder]
  to               = fr.se_d13_measures_tree
  effect           = "material"
  mechanism        = "buildMeasuresTree constructs the criterion allocated_from hierarchy with predicate and qualitative tags."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = [source.systems_plan, source.workbench_plan]
}

influence {
  from             = [dp.se_d14_junction_builder]
  to               = fr.se_d14_module_junction
  effect           = "material"
  mechanism        = "buildJunctionDiagram lays out the payload's S/C/F/? junction kinds as scope drawings and the junction table."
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
