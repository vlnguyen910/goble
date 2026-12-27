<script lang="ts" module>
  import { autocompletion, closeBrackets, closeBracketsKeymap, completionKeymap } from "@codemirror/autocomplete";
  import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
  import { MySQL, PostgreSQL, sql, SQLite, type SQLDialect } from "@codemirror/lang-sql";
  import { bracketMatching, HighlightStyle, syntaxHighlighting } from "@codemirror/language";
  import { highlightSelectionMatches, search, searchKeymap } from "@codemirror/search";
  import { Compartment, EditorState, Prec } from "@codemirror/state";
  import { drawSelection, EditorView, highlightActiveLine, keymap, lineNumbers } from "@codemirror/view";
  import { tags } from "@lezer/highlight";
  import type { SchemaColumns } from "$lib/api";
  import type { QueryTab } from "$lib/state/query.svelte";

  const language = new Compartment();
  const dialects: Record<string, SQLDialect> = { postgres: PostgreSQL, mysql: MySQL, sqlite: SQLite };

  const colors = HighlightStyle.define([
    { tag: [tags.keyword, tags.operatorKeyword, tags.bool, tags.null], color: "var(--mauve)" },
    { tag: tags.string, color: "var(--green)" },
    { tag: tags.number, color: "var(--peach)" },
    { tag: tags.comment, color: "var(--overlay2)" },
    { tag: tags.typeName, color: "var(--yellow)" },
    { tag: tags.standard(tags.name), color: "var(--teal)" },
    { tag: [tags.operator, tags.punctuation, tags.bracket], color: "var(--subtext0)" },
  ]);

  const theme = EditorView.theme(
    {
      "&": { height: "100%", color: "var(--text)", backgroundColor: "var(--base)", fontSize: "13px" },
      "&.cm-focused": { outline: "0" },
      ".cm-scroller": { fontFamily: "var(--font-mono)", lineHeight: "22px", fontVariantLigatures: "none" },
      ".cm-content": { padding: "12px 0", caretColor: "var(--text)" },
      ".cm-cursor": { borderLeftColor: "var(--text)" },
      ".cm-gutters": { backgroundColor: "var(--base)", color: "var(--overlay2)", border: "0" },
      ".cm-lineNumbers .cm-gutterElement": { minWidth: "46px", padding: "0 14px 0 0" },
      ".cm-activeLine": { backgroundColor: "color-mix(in srgb, var(--hover) 60%, transparent)" },
      "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground": {
        backgroundColor: "var(--surface1)",
      },
      ".cm-selectionMatch, .cm-matchingBracket": { backgroundColor: "var(--surface0)" },
      ".cm-tooltip": {
        backgroundColor: "var(--mantle)",
        border: "1px solid var(--surface1)",
        borderRadius: "6px",
        overflow: "hidden",
      },
      ".cm-tooltip.cm-tooltip-autocomplete > ul": { fontFamily: "var(--font-mono)", fontSize: "12px", scrollbarColor: "var(--surface1) transparent" },
      ".cm-tooltip.cm-tooltip-autocomplete > ul > li": { padding: "4px 8px" },
      ".cm-tooltip-autocomplete ul li[aria-selected]": { backgroundColor: "var(--surface0)", color: "var(--text)" },
      ".cm-panels": { backgroundColor: "var(--mantle)", color: "var(--text)", borderColor: "var(--surface0)" },
      ".cm-textfield": { backgroundColor: "var(--crust)", border: "1px solid var(--surface1)", borderRadius: "4px" },
      ".cm-button": { background: "var(--surface0)", border: "1px solid var(--surface1)", borderRadius: "4px" },
      ".cm-searchMatch": { backgroundColor: "var(--pending-surface)", outline: "1px solid var(--peach)" },
    },
    { dark: true },
  );

  function sqlLanguage(driver: string, schema: SchemaColumns, defaultSchema: string) {
    return sql({ dialect: dialects[driver], schema: schema as Record<string, Record<string, string[]>>, defaultSchema, upperCaseKeywords: true });
  }

  function createState(tab: QueryTab) {
    return EditorState.create({
      doc: tab.sql,
      extensions: [
        Prec.highest(
          keymap.of([
            {
              key: "Mod-Enter",
              run: () => {
                tab.run();
                return true;
              },
            },
          ]),
        ),
        lineNumbers(),
        history(),
        drawSelection(),
        bracketMatching(),
        closeBrackets(),
        autocompletion(),
        highlightActiveLine(),
        highlightSelectionMatches(),
        search({ top: true }),
        syntaxHighlighting(colors),
        theme,
        language.of([]),
        keymap.of([...closeBracketsKeymap, ...completionKeymap, ...searchKeymap, ...historyKeymap, ...defaultKeymap, indentWithTab]),
        EditorView.contentAttributes.of({ "aria-label": "Câu lệnh SQL" }),
        EditorView.updateListener.of((u) => {
          if (u.docChanged) tab.sql = u.state.doc.toString();
          if (u.docChanged || u.selectionSet) {
            const { from, to } = u.state.selection.main;
            tab.selection = u.state.sliceDoc(from, to);
          }
        }),
      ],
    });
  }
</script>

<script lang="ts">
  let { tab, driver, schema, defaultSchema }: { tab: QueryTab; driver: string; schema: SchemaColumns; defaultSchema: string } = $props();

  let view: EditorView | undefined = $state.raw();

  function mount(node: HTMLElement) {
    const editor = new EditorView({ parent: node, state: tab.editor ?? createState(tab) });
    view = editor;
    editor.focus();
    return () => {
      tab.editor = editor.state;
      editor.destroy();
    };
  }

  $effect(() => {
    view?.dispatch({ effects: language.reconfigure(sqlLanguage(driver, schema, defaultSchema)) });
  });
</script>

<div
  class="focus-within:after:border-ring relative h-full after:pointer-events-none after:absolute after:inset-0 after:z-10 after:border after:border-transparent"
  {@attach mount}
></div>
