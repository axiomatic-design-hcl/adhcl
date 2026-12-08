# Acceptance, change, and failure scenarios covering every active leaf FR
# criterion across version, validate (V1-V12), diagram (D1-D12), and the
# fourteen systems engineering diagrams (D1-D14).

# ---------------------------------------------------------------------------
# Version & Validation scenarios (V1-V12 from docs/axiomatic-design.md)
# ---------------------------------------------------------------------------

scenario "v1_version_isolation" {
  kind              = "change"
  verifies          = [fr.report_version.criterion.exact_version_line]
  vary              = [dp.version_handler]
  expect_affected   = [fr.report_version, fr.deliver_validation_report, fr.bridge_validated_snapshot, fr.build_core_tab_views]
  expect_unaffected = [fr.select_and_parse_source, fr.decode_and_resolve_graph, fr.select_snapshot, fr.assess_core, fr.assess_attachments, fr.deliver_diagram_bytes]
  under             = workload.semantic_changes
  description       = "V1: Change the linker-injected buildVersion while running in an unreadable directory; version succeeds without model access and reports embed the new identity."
  steps = [
    "Build adhcl with -ldflags '-X main.buildVersion=v0.2.1'.",
    "Run 'adhcl version' in an empty or unreadable working directory and expect 'adhcl v0.2.1' with exit code 0.",
    "Run 'adhcl validate' and 'adhcl diagram' on a valid model and expect the report header and generator meta tag to carry v0.2.1 while core assessment findings remain unchanged.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v2_directory_merge_determinism" {
  kind        = "operational"
  verifies    = [fr.select_and_parse_source.criterion.exact_input_and_syntax_admission]
  under       = workload.semantic_changes
  description = "V2: Split one valid model across immediate directory members and rename files to change lexical order; semantic findings stay equal with exact source ranges."
  steps = [
    "Place a valid multi-file design into a core directory with two immediate .ad.hcl files.",
    "Run 'adhcl validate <dir>' and record all findings and scopes.",
    "Rename the files to invert lexical order, re-run validate, and expect identical semantic conclusions with updated file ranges.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v3_invalid_syntax_and_refs" {
  kind        = "failure"
  verifies    = [fr.select_and_parse_source.criterion.exact_input_and_syntax_admission, fr.decode_and_resolve_graph.criterion.typed_graph_resolution]
  under       = workload.semantic_changes
  description = "V3: Supply forbidden HCL expressions (interpolation, functions) and wrong-kind or missing references; positioned errors appear and dependent analysis is blocked without panic."
  steps = [
    "Run 'adhcl validate' on a core file containing template interpolation and a function call; expect invalid_syntax at the exact line and core_assessment status blocked.",
    "Run 'adhcl validate' on a core file referencing a non-existent FR and a wrong-kind target; expect invalid_reference with exit code 1 and no guessed pairing findings.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v4_candidate_and_premise_selection" {
  kind        = "operational"
  verifies    = [fr.select_snapshot.criterion.coherent_snapshot_selection]
  under       = workload.semantic_changes
  description = "V4: Select an alternative candidate or incompatible context/premise; active snapshot updates cleanly while inactive records stay preserved."
  steps = [
    "Run 'adhcl validate --candidate decision.X.candidate.Y' on a multi-candidate design and expect only that candidate's DPs plus common selected DPs to activate.",
    "Request a candidate missing an ancestor or a mutually excluded context and expect invalid_selection with blocked core assessment and exit code 1.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v5_exact_unknown_over_default" {
  kind        = "operational"
  verifies    = [fr.assess_core.criterion.qualified_core_conclusions]
  under       = workload.semantic_changes
  description = "V5: Author an explicit unknown influence beside a scoped cells unlisted = 'none' default; the cell stays unknown and classification remains unresolved."
  steps = [
    "Run 'adhcl validate' on a scope declaring cells unlisted = 'none' and an explicit effect = 'unknown' influence on one off-diagonal cell.",
    "Expect that cell to remain unknown, unresolved_influence to be reported, and no uncoupled/decoupled classification to be claimed.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v6_pairing_order_and_cycles" {
  kind        = "operational"
  verifies    = [fr.assess_core.criterion.qualified_core_conclusions]
  under       = workload.semantic_changes
  description = "V6: Supply rectangular controls, ambiguous pairing, a permuted triangular matrix, and a cycle with unknowns; axes, pairings, orders, cycles, and unresolved status match the assessment contract."
  steps = [
    "Run 'adhcl validate' on conformance fixtures for ambiguous pairing, rectangular controls, permuted decoupled scopes, and cyclic scopes with unknown cells.",
    "Expect exact ambiguous_pairing / uncontrolled_requirement / redundant_control diagnostics, preserved axes, reported cycles, and unresolved status whenever unknown cells remain.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v7_invalid_required_attachment" {
  kind        = "failure"
  verifies    = [fr.assess_attachments.criterion.isolated_owner_outcomes]
  under       = workload.semantic_changes
  description = "V7: Add an invalid required attachment or duplicate Terraform binding to a valid manifest; core results stay intact while the owner stage fails and validate exits 1."
  steps = [
    "Run 'adhcl validate' on a .ad.project.hcl manifest containing an invalid html_view attachment (show_source_locations = false) and a duplicate PV binding address.",
    "Expect core_assessment status complete with valid core scopes, owner errors invalid_attachment and duplicate_binding, and exit code 1.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v8_owner_isolation_change" {
  kind              = "change"
  verifies          = [fr.assess_attachments.criterion.isolated_owner_outcomes]
  vary              = [dp.local_owner_registry]
  expect_affected   = [fr.assess_attachments, fr.deliver_validation_report, fr.bridge_validated_snapshot, fr.build_core_tab_views]
  expect_unaffected = [fr.report_version, fr.select_and_parse_source, fr.decode_and_resolve_graph, fr.select_snapshot, fr.assess_core, fr.se_d1_dmm, fr.se_d2_dsm, fr.deliver_diagram_bytes]
  under             = workload.semantic_changes
  description       = "V8: Change a valid owner payload or layout under fixed contracts; core conclusions stay identical while only the owner result and report/engineering owner view update."
  steps = [
    "Toggle a valid html_view attachment layout between requirements_first and matrices_first in a manifest project.",
    "Run 'adhcl validate' before and after and expect identical core scopes and findings, with binding/behavior owners reporting unknown and unavailable_external_input.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v9_profile_completeness_gates" {
  kind        = "operational"
  verifies    = [fr.assess_core.criterion.qualified_core_conclusions, fr.deliver_validation_report.criterion.faithful_validation_delivery]
  under       = workload.semantic_changes
  description = "V9: Run both source and architecture profiles on a model with incomplete module contracts; underlying findings stay identical while severity and exit code follow the profile."
  steps = [
    "Run 'adhcl validate --profile source' on a model missing a leaf module contract and expect incomplete_module_contract as a warning with exit code 0.",
    "Run 'adhcl validate --profile architecture' on the same model and expect the same finding promoted to error with exit code 1.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v10_empirical_wilson_evidence" {
  kind        = "operational"
  verifies    = [fr.assess_core.criterion.qualified_core_conclusions]
  under       = workload.semantic_changes
  description = "V10: Supply incompatible evidence exposures and finite all-success joint trials; incompatible evidence stays unresolved and all-success trials retain Wilson lower bounds < 1."
  steps = [
    "Run 'adhcl validate' on a decision with mismatched candidate version/horizon evidence and expect incomparable_evidence warning with unresolved feasibility.",
    "Run 'adhcl validate' on a decision with matching joint trials having 0 failures and expect a two-sided Wilson interval with lower bound strictly below 1 and positive upper information bound.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v11_usage_and_output_failures" {
  kind        = "failure"
  verifies    = [fr.deliver_validation_report.criterion.faithful_validation_delivery]
  under       = workload.semantic_changes
  description = "V11: Fail stdout delivery or pass invalid CLI usage; output failure writes stderr diagnostics and exits 1, while usage failure exits 2 without reading models."
  steps = [
    "Run 'adhcl validate' redirected to /dev/full and expect stderr 'adhcl: cannot deliver validation report' with exit code 1.",
    "Run 'adhcl validate --unknown-flag examples/minimal.ad.hcl' and expect exit code 2 on stderr without file access.",
  ]
  cites = source.axiomatic_design_doc
}

scenario "v12_symlink_escape" {
  kind        = "failure"
  verifies    = [fr.select_and_parse_source.criterion.exact_input_and_syntax_admission]
  under       = workload.semantic_changes
  description = "V12: Point a manifest core_files entry through a symbolic link escaping the manifest directory; containment fails before reading the target."
  steps = [
    "Create a manifest directory containing a symlink to a .ad.hcl file outside the directory and list it in core_files.",
    "Run 'adhcl validate <manifest>' and expect input_failure citing path escape with exit code 1.",
  ]
  cites = source.axiomatic_design_doc
}

# ---------------------------------------------------------------------------
# Diagram outer & core view scenarios (D1-D12 from diagram-implementation-plan.md)
# ---------------------------------------------------------------------------

scenario "d1_diagram_stdout_and_tabs" {
  kind        = "operational"
  verifies    = [fr.build_core_tab_views.criterion.complete_core_tab_views]
  under       = workload.semantic_changes
  description = "D1: Run 'adhcl diagram examples/architecture.ad.hcl' and verify one complete HTML document on stdout with all reader tabs, single home rows, and empty stderr."
  steps = [
    "Run 'adhcl diagram examples/architecture.ad.hcl'.",
    "Expect exit code 0, empty stderr, and stdout containing Start, Business, Product, Architecture, Engineering, Trace and Impact, Risks and Evidence, Systems Engineering, and Guide tabs.",
  ]
  cites = source.diagram_plan
}

scenario "d2_diagram_output_flags" {
  kind        = "operational"
  verifies    = [fr.deliver_diagram_bytes.criterion.atomic_buffered_delivery]
  under       = workload.semantic_changes
  description = "D2: Run diagram with -o FILE, --output FILE, and --output=FILE; each writes identical bytes to FILE with empty stdout."
  steps = [
    "Run 'adhcl diagram' three times using -o, --output, and --output= targeting separate temporary files.",
    "Expect exit code 0, empty stdout, and byte-for-byte equality with stdout output from D1.",
  ]
  cites = source.diagram_plan
}

scenario "d3_diagram_byte_determinism" {
  kind        = "operational"
  verifies    = [fr.build_trace_map.criterion.readable_deterministic_trace_map, fr.render_diagram_html.criterion.self_contained_escaped_accessible_page]
  under       = workload.semantic_changes
  description = "D3: Run 'adhcl diagram' twice on the same model; both outputs match byte for byte with zero timestamps or external network links."
  steps = [
    "Run 'adhcl diagram examples/architecture.ad.hcl' twice into two buffers.",
    "Compare buffers byte-for-byte and verify no external http/https script/stylesheet/font references appear.",
  ]
  cites = source.diagram_plan
}

scenario "d4_diagram_overwrite_permissions" {
  kind        = "operational"
  verifies    = [fr.deliver_diagram_bytes.criterion.atomic_buffered_delivery]
  under       = workload.semantic_changes
  description = "D4: Overwrite an existing file with custom permissions via -o; the new HTML replaces the content while preserving the existing file mode."
  steps = [
    "Create an existing output file with permissions 0600 and sentinel content.",
    "Run 'adhcl diagram -o <file> examples/architecture.ad.hcl' and expect exit code 0, updated HTML content, and preserved mode 0600.",
  ]
  cites = [source.diagram_plan, source.readme]
}

scenario "d5_diagram_missing_parent_dir" {
  kind        = "failure"
  verifies    = [fr.deliver_diagram_bytes.criterion.atomic_buffered_delivery]
  under       = workload.semantic_changes
  description = "D5: Pass -o pointing inside a non-existent directory; exit code 1 with path-named stderr error and no directory created."
  steps = [
    "Run 'adhcl diagram -o /tmp/missing-dir-adhcl/out.html examples/architecture.ad.hcl'.",
    "Expect exit code 1, stderr naming the path, and no created directory or file.",
  ]
  cites = source.diagram_plan
}

scenario "d6_diagram_stdout_failure" {
  kind        = "failure"
  verifies    = [fr.deliver_diagram_bytes.criterion.atomic_buffered_delivery]
  under       = workload.semantic_changes
  description = "D6: Redirect diagram stdout to /dev/full; exit code 1 with delivery failure on stderr."
  steps = [
    "Run 'adhcl diagram examples/architecture.ad.hcl > /dev/full'.",
    "Expect exit code 1 and stderr beginning with 'adhcl: cannot deliver diagram:'.",
  ]
  cites = source.diagram_plan
}

scenario "d7_blocked_diagram_preserves_file" {
  kind        = "failure"
  verifies    = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment]
  under       = workload.semantic_changes
  description = "D7: Run diagram -o on a model with syntax errors targeting an existing file; exit 1, text findings go to stderr, and the existing file stays untouched."
  steps = [
    "Create an existing output file with known sentinel bytes.",
    "Run 'adhcl diagram -o <file>' on a model with an invalid_syntax error.",
    "Expect exit code 1, validate text diagnostics on stderr, empty stdout, and unchanged sentinel bytes in <file>.",
  ]
  cites = source.diagram_plan
}

scenario "d8_diagram_cli_usage_errors" {
  kind        = "failure"
  verifies    = [fr.parse_diagram_request.criterion.valid_diagram_request_or_exit2]
  under       = workload.semantic_changes
  description = "D8: Reject missing path, missing -o value, repeated -o flags, -oFILE, and 'validate -o x' with exit code 2."
  steps = [
    "Run 'adhcl diagram', 'adhcl diagram -o', 'adhcl diagram -o a -o b examples/minimal.ad.hcl', 'adhcl diagram -oout.html examples/minimal.ad.hcl', and 'adhcl validate -o out.html examples/minimal.ad.hcl'.",
    "Expect exit code 2 on stderr for every invocation without creating files.",
  ]
  cites = source.diagram_plan
}

scenario "d9_diagram_xss_escaping" {
  kind        = "failure"
  verifies    = [fr.render_diagram_html.criterion.self_contained_escaped_accessible_page]
  under       = workload.semantic_changes
  description = "D9: Author a model statement containing '<script>alert(1)</script>' and quotes; rendered HTML escapes the payload and adds no injected script element."
  steps = [
    "Run 'adhcl diagram' on a valid model whose FR statement embeds '<script>alert(1)</script>\"&'.",
    "Expect exit code 0, escaped text in the HTML output, and zero injected <script> elements.",
  ]
  cites = source.diagram_plan
}

scenario "d10_diagram_with_errors_delivers" {
  kind        = "operational"
  verifies    = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment]
  under       = workload.semantic_changes
  description = "D10: Run diagram on a complete assessment containing a failed_expectation error; exit code 0 and the rendered page displays the error finding."
  steps = [
    "Run 'adhcl diagram' on a model whose core assessment completes with a failed_expectation finding.",
    "Expect exit code 0 and the HTML page displaying the failed_expectation error code and count.",
  ]
  cites = source.diagram_plan
}

scenario "d11_diagram_manifest_directory_parity" {
  kind        = "operational"
  verifies    = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment, fr.build_core_tab_views.criterion.complete_core_tab_views]
  under       = workload.semantic_changes
  description = "D11: Run validate and diagram on a core directory and on examples/project/model.ad.project.hcl; findings and owner outcomes in the page match validate."
  steps = [
    "Run 'adhcl validate' and 'adhcl diagram' on examples/project/model.ad.project.hcl and on the design/ core directory.",
    "Compare findings, scopes, and owner outcomes and expect exact parity.",
  ]
  cites = source.diagram_plan
}

scenario "d12_diagram_candidate_context" {
  kind        = "operational"
  verifies    = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment]
  under       = workload.semantic_changes
  description = "D12: Run diagram with --candidate and --context; the rendered page shows the selected candidate/context and matrices matching validate."
  steps = [
    "Run 'adhcl diagram --context context.semantic_changes' on a multi-context design.",
    "Expect the page header and matrices to match 'adhcl validate --context context.semantic_changes'.",
  ]
  cites = source.diagram_plan
}

# ---------------------------------------------------------------------------
# Systems Engineering subsystem & D1-D14 scenarios (from systems plan)
# ---------------------------------------------------------------------------

scenario "se_text_and_index_coverage" {
  kind        = "operational"
  verifies    = [fr.se_diagram_explanations.criterion.complete_fourteen_about_entries, fr.se_diagram_index.criterion.complete_se_tab_index]
  under       = workload.semantic_changes
  description = "Verify all fourteen SE diagrams have What/How/Who plain-English entries, fourteen Systems tab index cards, accurate HasData flags, home-tab links for D1/D6/D11/D14, and a dynamic used-symbol legend."
  steps = [
    "Build a diagram.Page on a complete model and on a minimal model.",
    "Check that all 14 diagrams have non-empty What, How, and Who slices, 14 index cards exist with accurate HasData values, and Systems.Symbols lists only symbols present in active GridMatrix views.",
  ]
  cites = source.systems_plan
}

scenario "se_grid_size_guard_split" {
  kind        = "operational"
  verifies    = [fr.se_accessible_matrix_grid.criterion.lossless_accessible_grid_guard]
  under       = workload.semantic_changes
  description = "Feed a GridMatrix exceeding 40 rows or 40 columns across multiple top-level branches into guardGrid; verify it splits by branch without dropping any row, column, or cell."
  steps = [
    "Construct a GridMatrix with 45 rows across two top-level branches.",
    "Invoke guardGrid and assert the returned parts each respect the split and their union contains all 45 rows and every original cell value.",
  ]
  cites = source.systems_plan
}

scenario "se_layout_geometry_invariants" {
  kind        = "operational"
  verifies    = [fr.se_geometric_layouts.criterion.non_overlapping_connected_geometry]
  under       = workload.semantic_changes
  description = "Exercise layoutTree and layoutGraph on multi-level hierarchies and laned graphs; assert zero overlapping boxes, border-anchored edges, and deterministic integer coordinates."
  steps = [
    "Run layoutTree and layoutGraph twice on identical multi-branch inputs.",
    "Assert pairwise box intersections are empty, every edge starts and ends on its source and target box borders, and both runs produce identical coordinates.",
  ]
  cites = source.systems_plan
}

scenario "se_d1_d2_d3_matrices" {
  kind        = "operational"
  verifies    = [fr.se_d1_dmm.criterion.d1_equals_master_matrix, fr.se_d2_dsm.criterion.d2_faithful_dsm, fr.se_d3_mdm.criterion.d3_accurate_mdm_counts]
  under       = workload.semantic_changes
  description = "Verify D1 (DMM), D2 (DSM), and D3 (MDM) against decoupled, coupled, ambiguous, and minimal models."
  steps = [
    "Build diagram views for examples/architecture.ad.hcl, a coupled fixture, and an ambiguous-pairing fixture.",
    "Assert D1 matches the master matrix and design order, D2 places no mark above the diagonal when decoupled, boxes cycles when coupled, and emits a gap card when ambiguous.",
    "Assert every D3 summary count equals the exact mark count in its detail GridMatrix and absent PVs render a gap block.",
  ]
  cites = source.systems_plan
}

scenario "se_d4_d14_graphs" {
  kind        = "operational"
  verifies    = [fr.se_d4_requirement_diagram.criterion.d4_declared_requirement_arrows, fr.se_d14_module_junction.criterion.d14_classification_derived_junctions]
  under       = workload.semantic_changes
  description = "Verify D4 (Requirement Diagram) and D14 (Module Junction Diagram) SVG graphs and tables."
  steps = [
    "Build diagram views on a hierarchical model with missing criteria on one FR and uncoupled, decoupled, coupled, and unresolved scopes.",
    "Assert every D4 arrow traces to a declared ref or effective need, missing criteria emit one stub box, and D14 maps uncoupled->S, decoupled->C, coupled->F, and unresolved->? consistently with the junction table.",
  ]
  cites = source.systems_plan
}

scenario "se_d5_d9_d13_trees" {
  kind        = "operational"
  verifies    = [fr.se_d5_decomposition_tree.criterion.d5_mirrored_zigzag_tree, fr.se_d9_module_structure.criterion.d9_exact_module_containment, fr.se_d13_measures_tree.criterion.d13_exact_allocation_tree]
  under       = workload.semantic_changes
  description = "Verify D5 (Functional Decomposition Tree), D9 (Module Structure Diagram), and D13 (Measures Tree) SVG trees and nested lists."
  steps = [
    "Build diagram views on a hierarchical model containing rejected DPs, composite modules, omitted invariants, and allocated_from criteria (both operational and qualitative).",
    "Assert D5 SVG and nested list match hierarchy numbers with rejected DPs dashed, D9 draws only contains/within edges with Not in source gaps and no inferred port connectors, and D13 matches allocated_from links with qualitative criteria tagged Not measurable.",
  ]
  cites = source.systems_plan
}

scenario "se_d6_d12_tables" {
  kind        = "operational"
  verifies    = [fr.se_d6_rtm.criterion.d6_criterion_traceability, fr.se_d12_trade_study.criterion.d12_faithful_trade_tables]
  under       = workload.semantic_changes
  description = "Verify D6 (Requirements Traceability Matrix) and D12 (Trade Study Table) rows, links, and honest missing-evidence labels."
  steps = [
    "Build diagram views on a model with multiple decisions, selected/rejected candidates, and criteria with and without evidence.",
    "Assert D6 emits one row per criterion plus one per criterion-less FR with No recorded result where unlinked, and D12 shows exact candidate DP intersections and Insufficient evidence without fabricated scores.",
  ]
  cites = source.systems_plan
}

scenario "se_d7_d8_d10_d11_matrices" {
  kind        = "operational"
  verifies    = [fr.se_d7_vcrm.criterion.d7_exact_verification_marks, fr.se_d8_allocation_matrix.criterion.d8_exact_realization_and_state_marks, fr.se_d10_n2_chart.criterion.d10_exact_n2_dependencies, fr.se_d11_change_propagation.criterion.d11_consistent_propagation_and_comparison]
  under       = workload.semantic_changes
  description = "Verify D7 (VCRM), D8 (Allocation Matrix), D10 (N2 Chart), and D11 (Change Propagation Matrix and scenario comparison)."
  steps = [
    "Build diagram views on fixtures exercising scenario.verifies, module/PV realizes, owns_state/reads_state, module.dependencies cycles, omitted vs empty declarations, and change scenarios.",
    "Assert D7 V marks match verifies, D8 R/O marks match realizes and state declarations, D10 boxes dependency cycles and distinguishes omitted dependencies, and D11 matches assessment.Impacts while comparing change scenarios as agrees, differs, or unknown.",
  ]
  cites = source.systems_plan
}

scenario "se_builder_independence_change" {
  kind              = "change"
  verifies          = [fr.se_d2_dsm.criterion.d2_faithful_dsm, fr.se_diagram_index.criterion.complete_se_tab_index]
  vary              = [dp.se_d2_dsm_builder]
  expect_affected   = [fr.se_d2_dsm, fr.se_diagram_index, fr.render_diagram_html]
  expect_unaffected = [fr.se_d1_dmm, fr.se_d3_mdm, fr.se_d4_requirement_diagram, fr.se_d5_decomposition_tree, fr.se_d6_rtm, fr.se_d7_vcrm, fr.se_d8_allocation_matrix, fr.se_d9_module_structure, fr.se_d10_n2_chart, fr.se_d11_change_propagation, fr.se_d12_trade_study, fr.se_d13_measures_tree, fr.se_d14_module_junction, fr.build_trace_map, fr.deliver_diagram_bytes]
  under             = workload.semantic_changes
  description       = "Varying one SE diagram builder (D2 DSM) affects only D2, the Systems tab index, and HTML rendering; all thirteen sibling SE builders remain unaffected."
  steps = [
    "Modify formatting or cycle presentation inside systems_dsm.go without changing builder indexes or GridMatrix contracts.",
    "Run diagram unit tests across all fourteen builders and assert only D2 output, D2 index/legend aggregation, and rendered HTML change.",
  ]
  cites = [source.axiomatic_design_doc, source.systems_plan]
}

scenario "se_trace_map_contrast_and_edges" {
  kind        = "operational"
  verifies    = [fr.build_trace_map.criterion.readable_deterministic_trace_map]
  under       = workload.semantic_changes
  description = "Verify trace map draws influence edges only for the selected DP and preserves >= 4.5:1 text contrast on non-selected boxes."
  steps = [
    "Generate an HTML diagram on a multi-DP model and inspect the trace map SVG with and without JavaScript.",
    "Assert only edges for DefaultImpact (or the clicked DP) are drawn and non-impacted box text maintains >= 4.5:1 contrast.",
  ]
  cites = source.systems_plan
}

scenario "se_browser_reflow_and_contrast" {
  kind        = "operational"
  verifies    = [fr.render_diagram_html.criterion.self_contained_escaped_accessible_page]
  under       = workload.semantic_changes
  description = "Open generated pages in a headless browser at 390 px and 1280 px widths; assert zero console errors, no horizontal page overflow beyond viewport width, and single gap tags."
  steps = [
    "Run the diagram browser accessibility test on generated HTML pages at 390 x 844 and 1280 x 900 viewports.",
    "Assert zero browser console errors, document scrollWidth <= viewport width on every tab, and one gap tag per missing field.",
  ]
  cites = source.systems_plan
}
