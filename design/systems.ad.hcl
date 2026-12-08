# Systems Engineering Diagrams subsystem (Level 4B: FR3.3.3.1-FR3.3.3.5 /
# DP3.3.3.1-DP3.3.3.5 and Level 5B: all 14 individual SE diagrams D1-D14
# as uncoupled leaf FRs and DPs), sibling matrices, states, and PVs.

# ---------------------------------------------------------------------------
# States owned by SE primitives, index, and the 14 individual diagram builders
# ---------------------------------------------------------------------------

state "se_text_table" {
  description = "Fixed plain-English catalog of What/How/Who explanations, home-tab metadata, and SE glossary terms for D1-D14."
  cites       = source.systems_plan
}

state "se_grid_primitives" {
  description = "General accessible GridMatrix type, shared matrix symbol constants, and 40-row/column top-branch split guard."
  cites       = source.systems_plan
}

state "se_layout_primitives" {
  description = "Pure integer-coordinate tree layout and laned box-and-edge graph layout primitives."
  cites       = source.systems_plan
}

state "se_tab_index_state" {
  description = "Systems Engineering tab index cards (D1-D14 with HasData flags and home-tab links) and used-symbol legend."
  cites       = source.systems_plan
}

state "se_d1_view" {
  description = "D1 Domain Mapping Matrix (FR x DP) master-matrix view reference and HasData predicate."
  cites       = source.systems_plan
}

state "se_d2_view" {
  description = "D2 Design Structure Matrix (DP x DP) grid parts, cycle blocks, and pairing-finding links."
  cites       = source.systems_plan
}

state "se_d3_view" {
  description = "D3 Multi-Domain Matrix summary count grid and per-domain-pair detail blocks."
  cites       = source.systems_plan
}

state "se_d4_view" {
  description = "D4 Requirement Diagram per-root-FR laned SVG drawings and relation arrow tables."
  cites       = source.systems_plan
}

state "se_d5_view" {
  description = "D5 Functional Decomposition Tree mirrored FR/DP zigzag SVG drawing and nested outline list."
  cites       = source.systems_plan
}

state "se_d6_view" {
  description = "D6 Requirements Traceability Matrix criterion-level traceability rows and full-chain counts."
  cites       = source.systems_plan
}

state "se_d7_view" {
  description = "D7 Verification Cross-Reference Matrix criterion-by-scenario grid parts with evidence row."
  cites       = source.systems_plan
}

state "se_d8_view" {
  description = "D8 Allocation Matrix DP-to-module/PV realization grid and state ownership/read grid."
  cites       = source.systems_plan
}

state "se_d9_view" {
  description = "D9 Module Structure Diagram containment SVG tree with contract compartments and nested list."
  cites       = source.systems_plan
}

state "se_d10_view" {
  description = "D10 Module Dependency N2 Chart topologically ordered module dependency grids and cycle list."
  cites       = source.systems_plan
}

state "se_d11_view" {
  description = "D11 Change Impact and Propagation Matrix DP-by-FR grid parts and change-scenario comparison rows."
  cites       = source.systems_plan
}

state "se_d12_view" {
  description = "D12 Trade Study Table per-decision candidate comparison tables with feasibility and Wilson bounds."
  cites       = source.systems_plan
}

state "se_d13_view" {
  description = "D13 Measures Tree criterion allocated_from hierarchy SVG drawing and nested list."
  cites       = source.systems_plan
}

state "se_d14_view" {
  description = "D14 Module Junction Diagram S/C/F/? scope composition SVG drawings and junction table."
  cites       = source.systems_plan
}

# ---------------------------------------------------------------------------
# Level 4B: Children of DP3.3.3 (systems_diagrams_subsystem)
# ---------------------------------------------------------------------------

fr "se_diagram_explanations" {
  alias      = "FR3.3.3.1"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Provide fixed plain-English What, How, and Who descriptions, home-tab metadata, and glossary definitions for all fourteen systems engineering diagrams."
  bounded_by = [constraint.self_contained_accessible_html, constraint.not_sysml]
  cites      = [source.axiomatic_design_doc, source.systems_plan]

  criterion "complete_fourteen_about_entries" {
    statement      = "Every diagram D1 through D14 has non-empty What, How, and Who plain-English paragraphs and a registered DiagramInfo entry."
    metric         = "count of D1-D14 diagrams with complete What, How, and Who plain-English entries"
    op             = "=="
    value          = 14
    unit           = "diagrams"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_accessible_matrix_grid" {
  alias      = "FR3.3.3.2"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Represent every SE matrix diagram in one accessible GridMatrix form and split matrices exceeding 40 rows or 40 columns by top-level branch without losing any row or column."
  bounded_by = [constraint.self_contained_accessible_html, constraint.no_derived_logic_in_presentation]
  cites      = [source.axiomatic_design_doc, source.systems_plan]

  criterion "lossless_accessible_grid_guard" {
    statement      = "GridMatrix preserves every row, column, cell symbol, label kind, and source location, and guardGrid splits grids exceeding 40 rows or 40 columns by top-level branch with zero lost cells."
    metric         = "GridMatrix size guard threshold for rows and columns before top-branch splitting with zero lost rows or columns"
    op             = "=="
    value          = 40
    unit           = "rows_or_columns"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_geometric_layouts" {
  alias      = "FR3.3.3.3"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Compute deterministic integer-coordinate tree and laned box-and-edge graph layouts with zero overlapping boxes and every edge terminating on its two box borders."
  bounded_by = [constraint.go_native_hcl, constraint.self_contained_accessible_html]
  cites      = [source.axiomatic_design_doc, source.systems_plan]

  criterion "non_overlapping_connected_geometry" {
    statement      = "Both layoutTree and layoutGraph produce deterministic integer coordinates with zero overlapping node bounding boxes and every edge anchored on its source and target box borders."
    metric         = "count of overlapping boxes or disconnected edge endpoints produced by layoutTree and layoutGraph"
    op             = "=="
    value          = 0
    unit           = "geometry_defects"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_diagram_views" {
  alias      = "FR3.3.3.4"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Build all fourteen standard systems engineering diagrams (D1-D14) solely from declared model references and assessed results, retaining ? unknowns and gap cards."
  bounded_by = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  cites      = [source.axiomatic_design_doc, source.systems_plan]

  criterion "fourteen_faithful_se_views" {
    statement      = "All fourteen SE diagram builders emit only declared links and assessed derivations, render ? for unknown cells, and emit gap cards when source data is absent."
    metric         = "count of independent SE diagram views built strictly from declared facts and assessment results"
    op             = "=="
    value          = 14
    unit           = "diagrams"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_diagram_index" {
  alias      = "FR3.3.3.5"
  parent     = dp.systems_diagrams_subsystem
  need       = [need.systems_engineering_views]
  statement  = "Index all fourteen diagrams on the Systems Engineering tab with data availability flags, dynamic symbol legend, and links to diagrams homed on other tabs (D1, D6, D11, D14)."
  bounded_by = [constraint.self_contained_accessible_html]
  cites      = [source.axiomatic_design_doc, source.systems_plan]

  criterion "complete_se_tab_index" {
    statement      = "Systems.Cards lists all 14 diagrams with accurate HasData status, se-dN anchors or home-tab titles, and a legend containing exactly the symbols used by active grid diagrams."
    metric         = "count of diagram index cards emitted on the Systems Engineering tab with accurate HasData and home links"
    op             = "=="
    value          = 14
    unit           = "cards"
    under          = workload.semantic_changes
    allocated_from = fr.build_systems_diagrams.criterion.complete_systems_engineering_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

dp "se_text_catalog" {
  alias          = "DP3.3.3.1"
  controls       = [fr.se_diagram_explanations]
  responsibility = "Hold all fixed plain-English diagram explanations, diagram metadata (D1-D14), and SE glossary definitions in one table (systems_text.go)."
  decision       = "selected"
  owns_state     = [state.se_text_table]
  cites          = [source.axiomatic_design_doc, source.systems_plan]
}

dp "se_grid_matrix_primitive" {
  alias          = "DP3.3.3.2"
  controls       = [fr.se_accessible_matrix_grid]
  responsibility = "Provide the general GridMatrix view model, shared matrix symbol/cell helpers, and the 40-row/column top-branch size guard (grid.go, systems_matrices.go)."
  decision       = "selected"
  owns_state     = [state.se_grid_primitives]
  cites          = [source.axiomatic_design_doc, source.systems_plan]
}

dp "se_layout_engines" {
  alias          = "DP3.3.3.3"
  controls       = [fr.se_geometric_layouts]
  responsibility = "Provide two model-free pure integer layout functions, layoutTree and layoutGraph, reusing text wrapping and box dimensions (layout_tree.go, layout_graph.go)."
  decision       = "selected"
  owns_state     = [state.se_layout_primitives]
  cites          = [source.axiomatic_design_doc, source.systems_plan]
}

dp "se_diagram_builders" {
  alias          = "DP3.3.3.4"
  controls       = [fr.se_diagram_views]
  responsibility = "Organize fourteen independent pure diagram builder functions (D1-D14) that each read the assessment result and shared builder indexes without reading each other's output."
  decision       = "selected"
  bounded_by     = [constraint.no_derived_logic_in_presentation, constraint.not_sysml]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.axiomatic_design_doc, source.systems_plan]
}

dp "se_tab_index" {
  alias          = "DP3.3.3.5"
  controls       = [fr.se_diagram_index]
  responsibility = "Assemble the Systems Engineering tab index cards, HasData counts, home-tab titles, se-dN anchors, and used-symbol legend in systems.go."
  decision       = "selected"
  owns_state     = [state.se_tab_index_state]
  reads_state    = [state.se_text_table, state.se_d1_view, state.se_d2_view, state.se_d3_view, state.se_d4_view, state.se_d5_view, state.se_d6_view, state.se_d7_view, state.se_d8_view, state.se_d9_view, state.se_d10_view, state.se_d11_view, state.se_d12_view, state.se_d13_view, state.se_d14_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = [source.axiomatic_design_doc, source.systems_plan]
}

pv "pv_se_text_catalog" {
  alias    = "PV3.3.3.1"
  realizes = [dp.se_text_catalog]
  kind     = "go_file"
  address  = "internal/diagram/systems_text.go"
  cites    = source.systems_plan
}

pv "pv_se_grid_matrix_primitive" {
  alias    = "PV3.3.3.2"
  realizes = [dp.se_grid_matrix_primitive]
  kind     = "go_files"
  address  = "internal/diagram/grid.go; internal/diagram/systems_matrices.go"
  cites    = source.systems_plan
}

pv "pv_se_layout_engines" {
  alias    = "PV3.3.3.3"
  realizes = [dp.se_layout_engines]
  kind     = "go_files"
  address  = "internal/diagram/layout_tree.go; internal/diagram/layout_graph.go"
  cites    = source.systems_plan
}

pv "pv_se_tab_index" {
  alias    = "PV3.3.3.5"
  realizes = [dp.se_tab_index]
  kind     = "go_file"
  address  = "internal/diagram/systems.go"
  cites    = source.systems_plan
}

# Level 4B coupling matrix (matches docs/axiomatic-design.md exactly) -> decoupled:
# DP3.3.3.1, DP3.3.3.2, DP3.3.3.3, DP3.3.3.4, DP3.3.3.5

influence {
  from             = [dp.se_text_catalog]
  to               = fr.se_diagram_explanations
  effect           = "material"
  mechanism        = "The fixed text catalog directly supplies every diagram's What, How, and Who descriptions and glossary entries."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.se_grid_matrix_primitive]
  to               = fr.se_accessible_matrix_grid
  effect           = "material"
  mechanism        = "GridMatrix and guardGrid directly govern matrix representation and lossless branch splitting above 40 rows or columns."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.se_layout_engines]
  to               = fr.se_geometric_layouts
  effect           = "material"
  mechanism        = "layoutTree and layoutGraph directly compute box placement and border-anchored edge curves."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.se_diagram_builders]
  to               = fr.se_diagram_views
  effect           = "material"
  mechanism        = "The fourteen pure diagram builders directly determine the contents, gaps, and symbol marks of D1-D14."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.se_tab_index]
  to               = fr.se_diagram_index
  effect           = "material"
  mechanism        = "The Systems tab index builder directly emits the fourteen index cards, home-tab links, and dynamic symbol legend."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.se_grid_matrix_primitive]
  to               = fr.se_diagram_views
  effect           = "material"
  mechanism        = "Matrix diagram builders (D2, D3, D7, D8, D10, D11) emit GridMatrix values and rely on guardGrid and shared matrix helpers."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.se_layout_engines]
  to               = fr.se_diagram_views
  effect           = "material"
  mechanism        = "Tree and graph diagram builders (D4, D5, D9, D13, D14) rely on layoutTree and layoutGraph to position boxes and route edges."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.se_text_catalog]
  to               = fr.se_diagram_index
  effect           = "material"
  mechanism        = "The Systems tab index iterates diagramInfos from the fixed text catalog to produce the fourteen cards and home-tab links."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

influence {
  from             = [dp.se_diagram_builders]
  to               = fr.se_diagram_index
  effect           = "material"
  mechanism        = "The Systems tab index queries HasData() on every builder output and collects used symbols from every grid builder."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.axiomatic_design_doc
}

# Justified zeros in Level 4B
influence {
  from     = [dp.se_grid_matrix_primitive, dp.se_layout_engines, dp.se_diagram_builders, dp.se_tab_index]
  to       = fr.se_diagram_explanations
  effect   = "none"
  because  = "systems_text.go holds static plain-English text and metadata tables with zero dependency on grids, layouts, builders, or the index."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.se_text_catalog, dp.se_layout_engines, dp.se_diagram_builders, dp.se_tab_index]
  to       = fr.se_accessible_matrix_grid
  effect   = "none"
  because  = "GridMatrix and guardGrid are general matrix primitives independent of fixed text, SVG geometry layouts, specific diagram builders, and the tab index."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.se_text_catalog, dp.se_grid_matrix_primitive, dp.se_diagram_builders, dp.se_tab_index]
  to       = fr.se_geometric_layouts
  effect   = "none"
  because  = "layoutTree and layoutGraph are model-free pure geometry engines independent of text descriptions, matrix grids, diagram builders, and the tab index."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.se_text_catalog, dp.se_tab_index]
  to       = fr.se_diagram_views
  effect   = "none"
  because  = "The fourteen diagram builders derive only model/assessment data and do not read the prose catalog or the downstream tab index."
  under    = workload.semantic_changes
  holds_if = [assumption.read_only_downstream]
  cites    = source.axiomatic_design_doc
}

influence {
  from     = [dp.se_grid_matrix_primitive, dp.se_layout_engines]
  to       = fr.se_diagram_index
  effect   = "none"
  because  = "The tab index inspects only DiagramInfo metadata and the diagramData / gridSource interfaces of builder outputs, not internal grid splitting or SVG layout rules."
  under    = workload.semantic_changes
  holds_if = [assumption.fixed_stage_contracts]
  cites    = source.axiomatic_design_doc
}

expect "level4b_systems_decoupled" {
  scope          = dp.systems_diagrams_subsystem
  classification = "decoupled"
  order          = [dp.se_text_catalog, dp.se_grid_matrix_primitive, dp.se_layout_engines, dp.se_diagram_builders, dp.se_tab_index]
  basis          = "source"
  under          = workload.semantic_changes
  cites          = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# Level 5B: All 14 SE Diagrams as an uncoupled sibling set inside DP3.3.3.4
# ---------------------------------------------------------------------------

fr "se_d1_dmm" {
  alias     = "FR_D1"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Expose the leaf FR-by-DP master matrix as D1 Domain Mapping Matrix ordered by design order when available and preserving ? cells."
  cites     = source.systems_plan

  criterion "d1_equals_master_matrix" {
    statement      = "D1 exposes the exact master FR x DP matrix from the architecture tab, retaining every cell, pairing diagonal, and unknown count."
    metric         = "D1 cells and ordering equal the assessed master scope without dropping rows or masking unknowns"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d2_dsm" {
  alias     = "FR_D2"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Derive D2 Design Structure Matrix (DP x DP) from the uniquely paired master matrix with cycle blocks and coupling links, or a gap card when unpaired."
  cites     = source.systems_plan

  criterion "d2_faithful_dsm" {
    statement      = "D2 maps paired master DPs onto both axes in design order, highlights ScopeResult.Cycles blocks, and shows a gap card citing pairing findings when no unique pairing exists."
    metric         = "D2 reflects exact master DP-to-DP dependencies and cycle blocks or emits an unpaired gap card without inventing pairings"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d3_mdm" {
  alias     = "FR_D3"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D3 Multi-Domain Matrix with a domain summary count grid and detail grids for each declared cross-domain relation."
  cites     = source.systems_plan

  criterion "d3_accurate_mdm_counts" {
    statement      = "Each cell in the D3 summary grid equals the exact mark count in its detail GridMatrix, and empty blocks show Not in source."
    metric         = "D3 summary counts match detail block marks across all declared domain pairs with empty blocks shown as gaps"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d4_requirement_diagram" {
  alias     = "FR_D4"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D4 Requirement Diagram with one laned SVG graph and arrow table per root FR showing trace, deriveReqt, refine, satisfy, verify, and bounded_by relations."
  cites     = source.systems_plan

  criterion "d4_declared_requirement_arrows" {
    statement      = "Every arrow in D4 comes from a typed reference or derived effective need, missing criteria/DPs/scenarios appear as stub boxes, and SVG boxes do not overlap."
    metric         = "D4 renders non-overlapping per-root-FR requirement graphs and matching arrow tables with zero invented links"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d5_decomposition_tree" {
  alias     = "FR_D5"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D5 Functional Decomposition Tree displaying mirrored FR and DP hierarchies, zigzag arrows, scope classification badges, inactive DPs, and an accessible nested list."
  cites     = source.systems_plan

  criterion "d5_mirrored_zigzag_tree" {
    statement      = "D5 SVG and nested list contain the exact hierarchy IDs and numbers in the same order, showing inactive DPs dashed without children."
    metric         = "D5 mirrored FR/DP SVG tree and nested list match the model hierarchy numbers and inactive DP markings"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d6_rtm" {
  alias     = "FR_D6"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D6 Requirements Traceability Matrix with one row per acceptance criterion (plus criterion-less FRs) tracing from stakeholder and need through FR, DP, module, PV, scenario, and evidence."
  cites     = source.systems_plan

  criterion "d6_criterion_traceability" {
    statement      = "D6 emits one row per criterion plus one row per FR lacking criteria, traces leaf realizing modules/PVs, and marks unlinked evidence as No recorded result."
    metric         = "D6 covers every active criterion and criterion-less FR with exact upstream/downstream links and honest missing-evidence labels"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d7_vcrm" {
  alias     = "FR_D7"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D7 Verification Cross-Reference Matrix mapping every criterion against every scenario with scenario kind, verification counts, and a recorded-result evidence row."
  cites     = source.systems_plan

  criterion "d7_exact_verification_marks" {
    statement      = "Every V mark in D7 corresponds to an exact scenario.verifies reference, unverified criteria show count 0 and Missing, and no verification method is guessed."
    metric         = "D7 V marks and scenario counts exactly match scenario.verifies declarations and linked evidence blocks"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d8_allocation_matrix" {
  alias     = "FR_D8"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D8 Allocation Matrix showing active leaf DP realization by modules and PVs alongside a state ownership (O) and read (R) matrix."
  cites     = source.systems_plan

  criterion "d8_exact_realization_and_state_marks" {
    statement      = "Every R mark in the realization grid matches module.realizes or pv.realizes, unrealized leaf DPs show Not realized, and the state grid marks exact O and R links."
    metric         = "D8 realization and state grids match declared realizes, owns_state, and reads_state references with omitted ownership kept distinct"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d9_module_structure" {
  alias     = "FR_D9"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D9 Module Structure Diagram rendering composite containment trees with contract compartments and an accessible nested list without inventing port connectors."
  cites     = source.systems_plan

  criterion "d9_exact_module_containment" {
    statement      = "D9 draws one composition edge per module.contains/within relation, displays contract compartments with Not in source gaps where omitted, and infers no edges from free-text inputs/outputs."
    metric         = "D9 SVG tree and nested list exactly reflect module containment and declared contract compartments without inferred connectors"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d10_n2_chart" {
  alias     = "FR_D10"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D10 Module Dependency N2 Chart placing modules on the diagonal in topological order, marking declared dependencies with D, distinguishing omitted dependencies, and highlighting dependency cycles."
  cites     = source.systems_plan

  criterion "d10_exact_n2_dependencies" {
    statement      = "Every D mark matches module.dependencies, omitted dependencies render differently from empty dependencies = [], and strongly connected cycles are boxed and listed."
    metric         = "D10 marks exact module.dependencies, distinguishes omitted vs empty declarations, and reports all dependency cycles"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d11_change_propagation" {
  alias     = "FR_D11"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D11 Change Impact and Propagation Matrix from master assessment.Impacts together with a change-scenario comparison table reporting agrees, differs, or unknown."
  cites     = source.systems_plan

  criterion "d11_consistent_propagation_and_comparison" {
    statement      = "Every row in D11 matches assessment.Impacts (affected A and possible ?), and the comparison table classifies each change-scenario FR expectation as agrees, differs, or unknown without turning ? into agrees."
    metric         = "D11 propagation rows equal assessment.Impacts and scenario comparisons accurately report agrees, differs, or unknown"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d12_trade_study" {
  alias     = "FR_D12"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D12 Trade Study Table comparing candidates of each decision against addressed FRs, marking selected and inactive DPs, and reporting assessed feasibility and Wilson bounds or Insufficient evidence."
  cites     = source.systems_plan

  criterion "d12_faithful_trade_tables" {
    statement      = "Each decision produces one trade table with candidate columns, addressed FR rows, intersected DP cells, and assessed feasibility/information bounds without inventing weights or scores."
    metric         = "D12 renders one accurate trade table per decision showing only declared candidate DPs and assessed evidence status"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d13_measures_tree" {
  alias     = "FR_D13"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D13 Measures Tree rendering criterion allocation hierarchies from criterion.allocated_from as an SVG tree and nested list, tagging qualitative criteria as Not measurable."
  cites     = source.systems_plan

  criterion "d13_exact_allocation_tree" {
    statement      = "Every edge in D13 equals one criterion.allocated_from reference, operational criteria format exact predicates, and qualitative criteria show the Not measurable tag."
    metric         = "D13 SVG tree and nested list exactly reflect criterion.allocated_from links and predicate vs qualitative tags"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

fr "se_d14_module_junction" {
  alias     = "FR_D14"
  parent    = dp.se_diagram_builders
  need      = [need.systems_engineering_views]
  statement = "Build D14 Module Junction Diagram deriving S, C, F, and ? junctions from assessed scope classifications as laned SVG drawings paired with the engineering junction table."
  cites     = source.systems_plan

  criterion "d14_classification_derived_junctions" {
    statement      = "D14 maps uncoupled->S, decoupled->C, coupled->F, and unresolved->? for every assessed scope, linking unresolved scopes to their matrix and naming scope members consistently with the junction table."
    metric         = "D14 SVG junction drawings and table derive S/C/F/? strictly from ScopeResult.Classification without inventing composition"
    op             = "=="
    value          = true
    under          = workload.semantic_changes
    allocated_from = fr.se_diagram_views.criterion.fourteen_faithful_se_views
    origin         = "proposed"
    cites          = source.systems_plan
  }
}

# 14 Leaf DPs (builders for D1-D14)

dp "se_d1_dmm_builder" {
  alias          = "DP_D1"
  controls       = [fr.se_d1_dmm]
  responsibility = "Expose the master FR x DP matrix from page.Matrices as the D1 Domain Mapping Matrix view (masterMatrix in systems.go)."
  decision       = "selected"
  owns_state     = [state.se_d1_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d2_dsm_builder" {
  alias          = "DP_D2"
  controls       = [fr.se_d2_dsm]
  responsibility = "Build the paired DP x DP Design Structure Matrix and cycle blocks in systems_dsm.go using GridMatrix."
  decision       = "selected"
  owns_state     = [state.se_d2_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d3_mdm_builder" {
  alias          = "DP_D3"
  controls       = [fr.se_d3_mdm]
  responsibility = "Build the Multi-Domain Matrix summary grid and cross-domain detail blocks in systems_mdm.go using GridMatrix."
  decision       = "selected"
  owns_state     = [state.se_d3_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d4_requirement_builder" {
  alias          = "DP_D4"
  controls       = [fr.se_d4_requirement_diagram]
  responsibility = "Build per-root-FR requirement graphs and arrow tables in systems_graphs.go using layoutGraph."
  decision       = "selected"
  owns_state     = [state.se_d4_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d5_decomposition_builder" {
  alias          = "DP_D5"
  controls       = [fr.se_d5_decomposition_tree]
  responsibility = "Build the mirrored FR/DP zigzag functional decomposition tree and nested list in systems_trees.go using layoutTree."
  decision       = "selected"
  owns_state     = [state.se_d5_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d6_rtm_builder" {
  alias          = "DP_D6"
  controls       = [fr.se_d6_rtm]
  responsibility = "Build the criterion-level Requirements Traceability Matrix table in systems_tables.go."
  decision       = "selected"
  owns_state     = [state.se_d6_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d7_vcrm_builder" {
  alias          = "DP_D7"
  controls       = [fr.se_d7_vcrm]
  responsibility = "Build the criterion-by-scenario Verification Cross-Reference Matrix and recorded-result row in systems_vcrm.go using GridMatrix."
  decision       = "selected"
  owns_state     = [state.se_d7_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d8_allocation_builder" {
  alias          = "DP_D8"
  controls       = [fr.se_d8_allocation_matrix]
  responsibility = "Build the DP-to-module/PV realization grid and state ownership/read grid in systems_allocation.go using GridMatrix."
  decision       = "selected"
  owns_state     = [state.se_d8_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d9_module_structure_builder" {
  alias          = "DP_D9"
  controls       = [fr.se_d9_module_structure]
  responsibility = "Build the composite module containment tree with contract compartments and nested list in systems_trees.go using layoutTree."
  decision       = "selected"
  owns_state     = [state.se_d9_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d10_n2_builder" {
  alias          = "DP_D10"
  controls       = [fr.se_d10_n2_chart]
  responsibility = "Build the topologically ordered module dependency N2 chart and strongly connected cycle list in systems_n2.go using GridMatrix."
  decision       = "selected"
  owns_state     = [state.se_d10_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d11_propagation_builder" {
  alias          = "DP_D11"
  controls       = [fr.se_d11_change_propagation]
  responsibility = "Build the DP-by-FR change propagation grid and change-scenario comparison table in systems_propagation.go using GridMatrix."
  decision       = "selected"
  owns_state     = [state.se_d11_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d12_trade_study_builder" {
  alias          = "DP_D12"
  controls       = [fr.se_d12_trade_study]
  responsibility = "Build per-decision candidate trade study tables with assessed feasibility and Wilson bounds in systems_tables.go."
  decision       = "selected"
  owns_state     = [state.se_d12_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d13_measures_tree_builder" {
  alias          = "DP_D13"
  controls       = [fr.se_d13_measures_tree]
  responsibility = "Build the criterion allocation measures tree and nested list in systems_trees.go using layoutTree."
  decision       = "selected"
  owns_state     = [state.se_d13_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

dp "se_d14_junction_builder" {
  alias          = "DP_D14"
  controls       = [fr.se_d14_module_junction]
  responsibility = "Build S/C/F/? module junction graphs and table views from assessed scope classifications in systems_graphs.go using layoutGraph."
  decision       = "selected"
  owns_state     = [state.se_d14_view]
  holds_if       = [assumption.read_only_downstream]
  cites          = source.systems_plan
}

# Process variables for D1-D14 (one PV per leaf DP)

pv "pv_se_d1_dmm" {
  alias    = "PV_D1"
  realizes = [dp.se_d1_dmm_builder]
  kind     = "go_function"
  address  = "internal/diagram/systems.go:masterMatrix,masterOf"
  cites    = source.systems_plan
}

pv "pv_se_d2_dsm" {
  alias    = "PV_D2"
  realizes = [dp.se_d2_dsm_builder]
  kind     = "go_file"
  address  = "internal/diagram/systems_dsm.go:dsm"
  cites    = source.systems_plan
}

pv "pv_se_d3_mdm" {
  alias    = "PV_D3"
  realizes = [dp.se_d3_mdm_builder]
  kind     = "go_file"
  address  = "internal/diagram/systems_mdm.go:mdm"
  cites    = source.systems_plan
}

pv "pv_se_d4_requirement" {
  alias    = "PV_D4"
  realizes = [dp.se_d4_requirement_builder]
  kind     = "go_function"
  address  = "internal/diagram/systems_graphs.go:requirementDiagrams"
  cites    = source.systems_plan
}

pv "pv_se_d5_decomposition" {
  alias    = "PV_D5"
  realizes = [dp.se_d5_decomposition_builder]
  kind     = "go_function"
  address  = "internal/diagram/systems_trees.go:decomposition"
  cites    = source.systems_plan
}

pv "pv_se_d6_rtm" {
  alias    = "PV_D6"
  realizes = [dp.se_d6_rtm_builder]
  kind     = "go_function"
  address  = "internal/diagram/systems_tables.go:rtm"
  cites    = source.systems_plan
}

pv "pv_se_d7_vcrm" {
  alias    = "PV_D7"
  realizes = [dp.se_d7_vcrm_builder]
  kind     = "go_file"
  address  = "internal/diagram/systems_vcrm.go:vcrm"
  cites    = source.systems_plan
}

pv "pv_se_d8_allocation" {
  alias    = "PV_D8"
  realizes = [dp.se_d8_allocation_builder]
  kind     = "go_file"
  address  = "internal/diagram/systems_allocation.go:allocation"
  cites    = source.systems_plan
}

pv "pv_se_d9_module_structure" {
  alias    = "PV_D9"
  realizes = [dp.se_d9_module_structure_builder]
  kind     = "go_function"
  address  = "internal/diagram/systems_trees.go:moduleStructure"
  cites    = source.systems_plan
}

pv "pv_se_d10_n2" {
  alias    = "PV_D10"
  realizes = [dp.se_d10_n2_builder]
  kind     = "go_file"
  address  = "internal/diagram/systems_n2.go:n2"
  cites    = source.systems_plan
}

pv "pv_se_d11_propagation" {
  alias    = "PV_D11"
  realizes = [dp.se_d11_propagation_builder]
  kind     = "go_file"
  address  = "internal/diagram/systems_propagation.go:propagation"
  cites    = source.systems_plan
}

pv "pv_se_d12_trade_study" {
  alias    = "PV_D12"
  realizes = [dp.se_d12_trade_study_builder]
  kind     = "go_function"
  address  = "internal/diagram/systems_tables.go:trades"
  cites    = source.systems_plan
}

pv "pv_se_d13_measures_tree" {
  alias    = "PV_D13"
  realizes = [dp.se_d13_measures_tree_builder]
  kind     = "go_function"
  address  = "internal/diagram/systems_trees.go:measures"
  cites    = source.systems_plan
}

pv "pv_se_d14_junction" {
  alias    = "PV_D14"
  realizes = [dp.se_d14_junction_builder]
  kind     = "go_function"
  address  = "internal/diagram/systems_graphs.go:junctionDiagram"
  cites    = source.systems_plan
}

# Level 5B coupling matrix: 14 diagonal material influences + scoped default zero -> UNCOUPLED

cells "se_builders_unlisted_zero" {
  scope    = dp.se_diagram_builders
  unlisted = "none"
  because  = "Each of the fourteen SE diagram builders is a pure function reading only the shared builder indexes and validate.Result; no builder reads or mutates another builder's output."
  cites    = [source.axiomatic_design_doc, source.systems_plan]
}

influence {
  from             = [dp.se_d1_dmm_builder]
  to               = fr.se_d1_dmm
  effect           = "material"
  mechanism        = "masterMatrix wraps the architecture tab's master matrix to supply D1 availability and content."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d2_dsm_builder]
  to               = fr.se_d2_dsm
  effect           = "material"
  mechanism        = "b.dsm() transforms the paired master matrix into the DP x DP DSM grid and cycle blocks."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d3_mdm_builder]
  to               = fr.se_d3_mdm
  effect           = "material"
  mechanism        = "b.mdm() constructs the domain summary grid and per-pair cross-domain detail blocks."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d4_requirement_builder]
  to               = fr.se_d4_requirement_diagram
  effect           = "material"
  mechanism        = "b.requirementDiagrams() extracts typed requirement links, gap stubs, and laned SVG drawings."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d5_decomposition_builder]
  to               = fr.se_d5_decomposition_tree
  effect           = "material"
  mechanism        = "b.decomposition() builds the mirrored FR/DP zigzag SVG tree and nested outline list."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d6_rtm_builder]
  to               = fr.se_d6_rtm
  effect           = "material"
  mechanism        = "b.rtm() projects every acceptance criterion and criterion-less FR into need-to-evidence traceability rows."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d7_vcrm_builder]
  to               = fr.se_d7_vcrm
  effect           = "material"
  mechanism        = "b.vcrm() maps criterion rows against scenario columns with verification marks and evidence results."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d8_allocation_builder]
  to               = fr.se_d8_allocation_matrix
  effect           = "material"
  mechanism        = "b.allocation() constructs the DP realization grid and state ownership/read grid."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d9_module_structure_builder]
  to               = fr.se_d9_module_structure
  effect           = "material"
  mechanism        = "b.moduleStructure() builds the composite containment SVG tree with contract compartments and nested list."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d10_n2_builder]
  to               = fr.se_d10_n2_chart
  effect           = "material"
  mechanism        = "b.n2() orders modules topologically, marks declared dependencies, and isolates dependency cycles."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d11_propagation_builder]
  to               = fr.se_d11_change_propagation
  effect           = "material"
  mechanism        = "b.propagation() builds the DP x FR change propagation grid and compares change scenarios against master impacts."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d12_trade_study_builder]
  to               = fr.se_d12_trade_study
  effect           = "material"
  mechanism        = "b.trades() assembles candidate comparison tables, DP intersections, and assessed feasibility/Wilson bounds."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d13_measures_tree_builder]
  to               = fr.se_d13_measures_tree
  effect           = "material"
  mechanism        = "b.measures() constructs the criterion allocated_from hierarchy SVG tree and nested list."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

influence {
  from             = [dp.se_d14_junction_builder]
  to               = fr.se_d14_module_junction
  effect           = "material"
  mechanism        = "b.junctionDiagram() maps assessed scope classifications to S/C/F/? junction graphs and table views."
  mechanism_source = "source"
  under            = workload.semantic_changes
  cites            = source.systems_plan
}

expect "level5b_se_builders_uncoupled" {
  scope          = dp.se_diagram_builders
  classification = "uncoupled"
  basis          = "source"
  under          = workload.semantic_changes
  cites          = [source.axiomatic_design_doc, source.systems_plan]
}
