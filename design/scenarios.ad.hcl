# Acceptance, change, and failure scenarios covering every active leaf FR
# criterion across version, validate (V1-V12), diagram (D1-D15), the workbench
# shell, views, source panel, and color theme (W1-W8), and the six systems
# engineering diagrams.

# ---------------------------------------------------------------------------
# Version & Validation scenarios (V1-V12 from docs/axiomatic-design.md)
# ---------------------------------------------------------------------------

scenario "v1_version_isolation" {
  kind              = "change"
  verifies          = [fr.report_version.criterion.exact_version_line]
  vary              = [dp.version_handler]
  expect_affected   = [fr.report_version, fr.deliver_validation_report, fr.bridge_validated_snapshot, fr.build_navigation_presets, fr.embed_workbench_payload]
  expect_unaffected = [fr.select_and_parse_source, fr.decode_and_resolve_graph, fr.select_snapshot, fr.assess_core, fr.assess_attachments, fr.deliver_diagram_bytes]
  under             = workload.semantic_changes
  description       = "V1: Change the linker-injected buildVersion or the installed module version while running in an unreadable directory; version succeeds without model access and reports embed the new identity."
  steps = [
    "Build adhcl with -ldflags '-X main.buildVersion=v0.2.1'.",
    "Run 'adhcl version' in an empty or unreadable working directory and expect 'adhcl v0.2.1' with exit code 0.",
    "Run 'adhcl validate' and 'adhcl diagram' on a valid model and expect the report header and generator meta tag to carry v0.2.1 while core assessment findings remain unchanged.",
    "Install adhcl with 'go install github.com/axiomatic-design-hcl/adhcl/cmd/adhcl@v0.3.0' and expect 'adhcl version' to print 'adhcl v0.3.0'.",
    "Build adhcl with -buildvcs=false and no injected buildVersion and expect 'adhcl dev'.",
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
  expect_affected   = [fr.assess_attachments, fr.deliver_validation_report, fr.bridge_validated_snapshot, fr.build_context_snapshots]
  expect_unaffected = [fr.report_version, fr.select_and_parse_source, fr.decode_and_resolve_graph, fr.select_snapshot, fr.assess_core, fr.se_d6_rtm, fr.se_d14_module_junction, fr.deliver_diagram_bytes]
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

scenario "d1_diagram_stdout_and_workbench" {
  kind        = "operational"
  verifies    = [fr.project_model_records.criterion.faithful_record_projection, fr.render_workbench_views.criterion.payload_faithful_views]
  under       = workload.semantic_changes
  description = "D1: Run 'adhcl diagram examples/architecture.ad.hcl' and verify one complete HTML document on stdout with the embedded payload, the twelve workbench views, the six SE diagrams, and empty stderr."
  steps = [
    "Run 'adhcl diagram examples/architecture.ad.hcl'.",
    "Expect exit code 0, empty stderr, one JSON payload element holding every declared record, and the sections Overview, Product, Engineering, and Axiomatic Design.",
  ]
  cites = [source.diagram_plan, source.workbench_plan]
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
  verifies    = [fr.embed_workbench_payload.criterion.deterministic_escaped_payload_document, fr.render_diagram_html.criterion.self_contained_escaped_accessible_page]
  under       = workload.semantic_changes
  description = "D3: Run 'adhcl diagram' twice on the same model; both outputs match byte for byte with zero timestamps or outside resources."
  steps = [
    "Run 'adhcl diagram examples/architecture.ad.hcl' twice into two buffers.",
    "Compare buffers byte-for-byte and verify no external http/https script/stylesheet/font references appear and the payload JSON keys appear in the same order.",
  ]
  cites = [source.diagram_plan, source.workbench_plan]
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
  verifies    = [fr.render_diagram_html.criterion.self_contained_escaped_accessible_page, fr.embed_workbench_payload.criterion.deterministic_escaped_payload_document]
  under       = workload.semantic_changes
  description = "D9: Author a model statement containing '</script><script>alert(1)</script>', quotes, '&', and U+2028; the JSON payload element escapes them, cannot be terminated early, and no script element is injected."
  steps = [
    "Run 'adhcl diagram' on a valid model whose FR statement embeds '</script><script>alert(1)</script>\"&' and U+2028.",
    "Expect exit code 0, exactly one JSON payload element and one app script element in the document, escaped characters inside the JSON, and the original text shown unchanged when the page loads in a browser.",
  ]
  cites = [source.diagram_plan, source.workbench_plan]
}

scenario "d10_diagram_with_errors_delivers" {
  kind        = "operational"
  verifies    = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment]
  under       = workload.semantic_changes
  description = "D10: Run diagram on a complete assessment containing a failed_expectation error; exit code 0 and the Findings view displays the error finding."
  steps = [
    "Run 'adhcl diagram' on a model whose core assessment completes with a failed_expectation finding.",
    "Expect exit code 0 and the payload findings and the Findings view showing the failed_expectation error code and count.",
  ]
  cites = source.diagram_plan
}

scenario "d11_diagram_manifest_directory_parity" {
  kind        = "operational"
  verifies    = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment, fr.project_model_records.criterion.faithful_record_projection]
  under       = workload.semantic_changes
  description = "D11: Run validate and diagram on a core directory and on examples/project/model.ad.project.hcl; findings and owner outcomes in the payload match validate."
  steps = [
    "Run 'adhcl validate' and 'adhcl diagram' on examples/project/model.ad.project.hcl and on the design/ core directory.",
    "Compare findings, scopes, and owner outcomes in the payload and expect exact parity.",
  ]
  cites = source.diagram_plan
}

scenario "d12_diagram_candidate_context" {
  kind        = "operational"
  verifies    = [fr.bridge_validated_snapshot.criterion.shared_validation_assessment]
  under       = workload.semantic_changes
  description = "D12: Run diagram with --candidate and --context; the page opens on the requested context's snapshot and its matrices match validate."
  steps = [
    "Run 'adhcl diagram --context context.semantic_changes' on a multi-context design.",
    "Expect the initially active context and its matrices to match 'adhcl validate --context context.semantic_changes'.",
  ]
  cites = [source.diagram_plan, source.workbench_plan]
}

scenario "d13_diagram_per_context_snapshots" {
  kind        = "operational"
  verifies    = [fr.build_context_snapshots.criterion.one_derived_snapshot_per_context, fr.bridge_validated_snapshot.criterion.shared_validation_assessment]
  under       = workload.semantic_changes
  description = "D13: Run diagram on a design that declares two operating contexts; the payload embeds the unconditional snapshot plus one per context, each equal to validate for that context, and a blocked requested context exits 1."
  steps = [
    "Run 'adhcl diagram' on a design with two declared contexts and compare each payload snapshot with 'adhcl validate' using no context and each context under the same profile and candidate.",
    "Expect three snapshots with matching scopes, classifications, junction kinds, findings, and counts, and a requested context whose Snapshot is nil to write its diagnostics to stderr, exit 1, and leave an existing output file untouched.",
  ]
  cites = [source.diagram_plan, source.workbench_plan]
}

scenario "d14_diagram_navigation_presets" {
  kind        = "operational"
  verifies    = [fr.build_navigation_presets.criterion.generalized_navigation_presets]
  under       = workload.semantic_changes
  description = "D14: Run diagram on two differently shaped models (one with a coupled cycle and several top-level branches, one without a cycle); presets follow each model with no model-specific text."
  steps = [
    "Run 'adhcl diagram' on a model with three top-level FR branches, a coupled scope, and a blocked context, and on a model with one root FR and no cycle.",
    "Expect one focus preset per top-level branch, the first leaf FR as the single-FR focus, the first scope with more than one FR as the default scope, a context entry that names why the blocked context is not available, a guide entry for every finding code, junction, and classification, and no fixed branch or file names in either payload.",
  ]
  cites = source.workbench_plan
}

# ---------------------------------------------------------------------------
# Workbench shell and view scenarios
# ---------------------------------------------------------------------------

scenario "w1_workbench_keyboard_and_routing" {
  kind        = "operational"
  verifies    = [fr.render_workbench_shell.criterion.keyboard_navigable_shell]
  under       = workload.semantic_changes
  description = "W1: Drive the generated workbench by keyboard only; every section and tab, the search, the reading panel, the guide, and the context switcher are reachable, and the URL hash restores the state."
  steps = [
    "Open the generated page in a headless browser, press keys 1 to 4, Cmd/Ctrl+K, /, ?, and Esc, switch the operating context, select a record, and go back.",
    "Reload with the resulting URL hash and expect the same tab, selection, and context, no console error, and no network request; export the assessed JSON and expect it to equal the payload.",
  ]
  cites = source.workbench_plan
}

scenario "w2_matrix_unknown_cells_preserved" {
  kind        = "operational"
  verifies    = [fr.render_workbench_views.criterion.payload_faithful_views]
  under       = workload.semantic_changes
  description = "W2: Open the matrix from FRs to DPs on a model with unknown and unwritten influences; an unknown effect is marked unknown, an unwritten pair stays empty, neither is shown as no effect, and a trial shows the classification that the payload holds for it."
  steps = [
    "Generate a page for a model with an explicit unknown influence and open the matrix at the top level, at one inner level, and with every level open, then try the design without one cross influence.",
    "Expect every unknown cell to carry the unknown mark, every classification and order to equal the payload value of the scope, and the trial to equal the payload trial of that influence.",
  ]
  cites = source.workbench_plan
}

scenario "w3_payload_shape_change" {
  kind              = "change"
  verifies          = [fr.build_context_snapshots.criterion.one_derived_snapshot_per_context]
  vary              = [dp.context_snapshot_builder]
  expect_affected   = [fr.build_context_snapshots, fr.build_navigation_presets, fr.render_workbench_shell, fr.render_workbench_views, fr.se_d4_requirement_diagram, fr.se_d5_decomposition_tree, fr.se_d6_rtm, fr.se_d13_measures_tree, fr.se_d14_module_junction]
  expect_unaffected = [fr.project_model_records, fr.embed_workbench_payload, fr.se_diagram_explanations, fr.se_geometric_layouts, fr.se_d9_module_structure, fr.deliver_diagram_bytes, fr.parse_diagram_request, fr.report_version]
  under             = workload.semantic_changes
  description       = "W3: Change a snapshot field name or shape; the navigation presets, shell, views, and the five snapshot-reading SE diagrams must change with it, while record projection, embedding, layouts, text, and the context-free module diagram stay untouched."
  steps = [
    "Rename one snapshot key in snapshots.go and observe which client functions and Go tests fail.",
    "Expect only the navigation builder, shell, twelve views, and the D4, D5, D6, D13, and D14 builders to need updates.",
  ]
  cites = source.workbench_plan
}

scenario "d15_payload_source_texts" {
  kind        = "operational"
  verifies    = [fr.project_source_texts.criterion.assessed_source_texts]
  under       = workload.semantic_changes
  description = "D15: Build the payload for a single core file, a core directory, and a manifest; the payload holds the admitted text of every selected core file under the records' file names."
  steps = [
    "Run diagram.Build on validate.Run results for a core file, a two-file core directory, and a manifest that lists core files and attachments.",
    "Expect one source text per selected core file, sorted by file name, each byte-equal to the file and named like the file field of its records, and no attachment or manifest text.",
  ]
  cites = source.workbench_source_and_theme
}

scenario "w4_record_source_panel" {
  kind        = "operational"
  verifies    = [fr.show_record_source.criterion.record_source_panel]
  under       = workload.semantic_changes
  description = "W4: Open the source of a selected record and a whole file; the panel shows the payload text with the record's lines highlighted, follows the selection, and closes by Escape before the selection clears."
  steps = [
    "Open the generated page in a headless browser, select a record, and activate its source control; then pick another file in the panel.",
    "Expect the panel to show the payload text of the file with line numbers, exactly the record's start to end lines highlighted, a first Escape to close only the panel, a second Escape to clear the selection, and no network request.",
  ]
  cites = source.workbench_source_and_theme
}

scenario "w5_source_panel_change" {
  kind              = "change"
  verifies          = [fr.show_record_source.criterion.record_source_panel]
  vary              = [dp.source_panel]
  expect_affected   = [fr.show_record_source, fr.switch_color_theme]
  expect_unaffected = [fr.render_workbench_shell, fr.render_workbench_views, fr.embed_workbench_payload, fr.se_diagram_canvas, fr.project_source_texts, fr.project_model_records]
  under             = workload.semantic_changes
  description       = "W5: Change how the source panel lays out or highlights lines; the panel's outcome changes, and the theme outcome must be rechecked when the change touches its colors, while the shell, the views, the embedding, the SE canvas, and the payload stay untouched."
  steps = [
    "Change the line rendering or highlight rule of the source panel in source.js and workbench.css.",
    "Expect only the source panel checks to need updates, and the shell, view, canvas, and payload tests to pass unchanged.",
  ]
  cites = source.workbench_source_and_theme
}

scenario "w6_color_theme_switch" {
  kind        = "operational"
  verifies    = [fr.switch_color_theme.criterion.two_readable_themes]
  under       = workload.semantic_changes
  description = "W6: Switch between the light and the dark theme; every view keeps readable contrast, the choice survives a reload, and no color literal remains outside the token sets."
  steps = [
    "Check that both token sets in workbench.css define the same tokens, that every text and background token pair meets 4.5:1 contrast in each theme, and that the client scripts and workbench.css hold no color literal outside the token sets.",
    "Open the generated page in a headless browser with a dark system scheme and with a light one, activate the switch by pointer and by Enter, visit every view and the source panel in both themes, and reload; expect the matching data-theme and aria-pressed values, the saved choice after reload, no console error, and no network request.",
  ]
  cites = source.workbench_source_and_theme
}

scenario "w7_theme_token_change" {
  kind              = "change"
  verifies          = [fr.switch_color_theme.criterion.two_readable_themes]
  vary              = [dp.color_theme_switcher]
  expect_affected   = [fr.switch_color_theme]
  expect_unaffected = [fr.render_workbench_shell, fr.render_workbench_views, fr.show_record_source, fr.embed_workbench_payload, fr.se_d4_requirement_diagram, fr.se_diagram_canvas]
  under             = workload.semantic_changes
  description       = "W7: Change a token value of the dark theme; only the theme outcome changes, while the shell, the views, the source panel, the embedding, and the SE diagrams show the same facts."
  steps = [
    "Change one dark token value in workbench.css and rerun the contrast check and the browser smoke test.",
    "Expect only the contrast check to react, and every view, the source panel, and every SE diagram to show the same content in both themes.",
  ]
  cites = source.workbench_source_and_theme
}

scenario "w8_view_replacement" {
  kind              = "change"
  verifies          = [fr.render_workbench_shell.criterion.keyboard_navigable_shell]
  vary              = [dp.workbench_views]
  expect_affected   = [fr.render_workbench_views, fr.switch_color_theme]
  expect_unaffected = [fr.render_workbench_shell, fr.show_record_source, fr.embed_workbench_payload, fr.build_context_snapshots, fr.se_d4_requirement_diagram, fr.se_d5_decomposition_tree, fr.se_d6_rtm, fr.se_d9_module_structure, fr.se_d13_measures_tree, fr.se_d14_module_junction]
  under             = workload.semantic_changes
  description       = "W8: Replace every view with a different one under the same registry contract; routing, selection, keys, pointer notes, the reading panel, and the source panel keep working, because the shell reaches a view only through its registry entry."
  steps = [
    "Join the client scripts of the shell, the theme, and the source panel with two substitute views, and open the page in a headless browser.",
    "Move between the substitute views, select a matrix pair, press an arrow key, point at a cell, switch the source panel, and go back; expect the substitute hooks to receive each event, the address to follow, and no script error.",
  ]
  cites = source.workbench_plan
}

# ---------------------------------------------------------------------------
# Systems Engineering subsystem scenarios (six kept diagrams)
# ---------------------------------------------------------------------------

scenario "se_text_coverage" {
  kind        = "operational"
  verifies    = [fr.se_diagram_explanations.criterion.complete_six_about_entries]
  under       = workload.semantic_changes
  description = "Verify all six SE diagrams have What/How/Who plain-English entries and no text claims SysML conformance."
  steps = [
    "Load the workbench script in a test harness on a complete model and on a minimal model.",
    "Check that the six diagrams each have non-empty What, How, and Who entries and that no entry contains a SysML conformance claim.",
  ]
  cites = [source.systems_plan, source.workbench_plan]
}

scenario "se_layout_geometry_invariants" {
  kind        = "operational"
  verifies    = [fr.se_geometric_layouts.criterion.non_overlapping_connected_geometry]
  under       = workload.semantic_changes
  description = "Exercise the tree and graph layouts on multi-level hierarchies and laned graphs; assert zero overlapping boxes, border-anchored edges, and deterministic integer coordinates."
  steps = [
    "Run the tree and graph layouts twice on identical multi-branch inputs.",
    "Assert pairwise box intersections are empty, every edge starts and ends on its source and target box borders, and both runs produce identical coordinates.",
  ]
  cites = [source.systems_plan, source.workbench_plan]
}

scenario "se_canvas_navigation_and_export" {
  kind        = "operational"
  verifies    = [fr.se_diagram_canvas.criterion.usable_diagram_canvas]
  under       = workload.semantic_changes
  description = "Operate the SE diagrams by pointer and by keyboard on a complete model and on a small one; six tabs, pan, zoom, fit-to-view, a gap card or no tab where data is absent, and a PNG export without network requests."
  steps = [
    "Open the six SE diagram tabs in a headless browser with the keyboard, zoom, pan, and fit the canvas drawings to the view, and export a PNG.",
    "Assert six tabs on the complete model, working pan and zoom, a gap card or no tab for a diagram without source data, an export file that matches the visible drawing, and zero network requests.",
  ]
  cites = source.workbench_plan
}

scenario "se_d4_d14_graphs" {
  kind        = "operational"
  verifies    = [fr.se_d4_requirement_diagram.criterion.d4_declared_requirement_arrows, fr.se_d14_module_junction.criterion.d14_classification_derived_junctions]
  under       = workload.semantic_changes
  description = "Verify D4 (Requirement Diagram) and D14 (Module Junction Diagram) drawings and tables."
  steps = [
    "Generate a page for a hierarchical model with missing criteria on one FR and uncoupled, decoupled, coupled, and unresolved scopes.",
    "Assert every D4 arrow traces to a declared ref or inherited need, the coupled-cycle focus exists only for the coupled model, an FR without criteria gets one stub box, and D14 shows S, C, F, and ? exactly as delivered in the snapshot with unresolved scopes linking to their matrix.",
  ]
  cites = [source.systems_plan, source.workbench_plan]
}

scenario "se_d5_d9_d13_trees" {
  kind        = "operational"
  verifies    = [fr.se_d5_decomposition_tree.criterion.d5_mirrored_zigzag_tree, fr.se_d9_module_structure.criterion.d9_exact_module_containment, fr.se_d13_measures_tree.criterion.d13_exact_allocation_tree]
  under       = workload.semantic_changes
  description = "Verify D5 (Functional Decomposition Tree), D9 (Module Structure Diagram), and D13 (Measures Tree) drawings."
  steps = [
    "Generate a page for a hierarchical model containing rejected DPs, composite modules, omitted invariants, and allocated_from criteria (both operational and qualitative).",
    "Assert D5 shows the active FRs and DPs in snapshot order and no rejected DP, D9 draws only declared containment, dependencies, and flow steps with no inferred port connectors, and D13 matches allocated_from links with qualitative criteria tagged Not measurable.",
  ]
  cites = [source.systems_plan, source.workbench_plan]
}

scenario "se_d6_rtm_table" {
  kind        = "operational"
  verifies    = [fr.se_d6_rtm.criterion.d6_criterion_traceability]
  under       = workload.semantic_changes
  description = "Verify D6 (Requirements Traceability Matrix) rows, links, honest gap labels, and the CSV export."
  steps = [
    "Generate a page for a model with criteria with and without scenarios and evidence, and export the RTM as CSV.",
    "Assert one table row per active DP, Not written where no link exists, and a CSV file with one row per criterion plus one per criterion-less FR.",
  ]
  cites = [source.systems_plan, source.workbench_plan]
}

scenario "se_builder_independence_change" {
  kind              = "change"
  verifies          = [fr.se_d6_rtm.criterion.d6_criterion_traceability]
  vary              = [dp.se_d6_rtm_builder]
  expect_affected   = [fr.se_d6_rtm, fr.se_diagram_canvas, fr.switch_color_theme]
  expect_unaffected = [fr.se_d4_requirement_diagram, fr.se_d5_decomposition_tree, fr.se_d9_module_structure, fr.se_d13_measures_tree, fr.se_d14_module_junction, fr.se_geometric_layouts, fr.se_diagram_explanations, fr.render_workbench_views, fr.render_workbench_shell, fr.deliver_diagram_bytes]
  under             = workload.semantic_changes
  description       = "Varying one SE diagram builder (D6 RTM) affects only D6, the shared canvas, and the theme check of its colors; the five sibling SE builders, layouts, text, and the twelve workbench views remain unaffected."
  steps = [
    "Modify the RTM row construction in trace.js without changing payload fields or the layout functions.",
    "Run the browser test, which opens all six diagrams and the twelve views, and assert only the D6 table and its CSV file change.",
  ]
  cites = [source.axiomatic_design_doc, source.workbench_plan]
}

scenario "se_browser_reflow_and_contrast" {
  kind        = "operational"
  verifies    = [fr.render_diagram_html.criterion.self_contained_escaped_accessible_page]
  under       = workload.semantic_changes
  description = "Open generated pages in a headless browser at 390 px and 1280 px widths; assert zero console errors, no horizontal page overflow beyond viewport width, the noscript notice with JavaScript disabled, and keyboard focus visible on every control."
  steps = [
    "Run the diagram browser accessibility test on generated HTML pages at 390 x 844 and 1280 x 900 viewports, once with JavaScript enabled and once disabled.",
    "Assert zero browser console errors, document scrollWidth <= viewport width in every view, the noscript notice when JavaScript is disabled, and text contrast of at least 4.5:1.",
  ]
  cites = [source.systems_plan, source.workbench_plan]
}
