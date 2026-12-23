package views

// Shell class constants (2026-12-19, the Google-Voice frame on Tailwind).
//
// Every string is a COMPLETE Tailwind class list on purpose: Tailwind finds
// classes by reading source files as plain text, so a utility that only
// exists as a runtime concatenation never compiles. Select between full
// literals (templ.KV); never assemble one. tw.css.input scans this
// directory and scripts/build-tw-css.sh rebuilds the artifact.
//
// Vocabulary (tw.css.input): desk (>= 901px) is where the rail becomes a
// sidebar and the bottom bar leaves; wide (>= 1200px) is where three
// labelled columns fit. rail-icon is the compact class on <html> OR the
// forced 901-1199 window, desk only; rail-wide is its exact complement from
// wide up. The two never overlap, so no rule depends on stylesheet order.
// The hook names (wp-rail, wp-nav, wp-nav-link, ...) LEAD each list: they
// are the shell's JS and test contract and carry no style of their own.
const (
	// frameClass is the app frame: a phone-width column stack that becomes
	// the rail | workspace | phone-column grid on desk. The grid's column
	// template is root-state keyed and lives in app.css (app frame state).
	frameClass = "relative isolate flex min-h-dvh flex-col max-desk:gap-y-4 desk:grid desk:grid-rows-[auto_minmax(0,1fr)] desk:gap-x-(--shell-gap) desk:pb-6 desk:pe-8"

	// headerClass is the top bar over the workspace and the phone column;
	// the rail rises past it (row 1 to 2), so no strip crosses the rail.
	headerClass = "wp-header sticky top-0 z-10 flex min-h-(--header-h) items-center gap-2 bg-page/85 px-3.5 backdrop-blur-md max-desk:-order-4 desk:col-start-2 desk:col-end-[-1] desk:row-start-1 desk:gap-3 desk:px-6"

	// brandClass is the mark + wordmark lockup that leads the top bar (the
	// wordmark drops below 480px; the mark stays).
	brandClass      = "wp-brand flex shrink-0 items-center gap-2 text-[1rem] font-bold tracking-[-0.02em] text-ink no-underline"
	brandMarkClass  = "wp-brand-mark size-[26px] shrink-0"
	brandWordClass  = "max-[480px]:hidden"
	brandFillClass  = "wp-mark-bg fill-accent"
	brandGlyphClass = "wp-mark-fg fill-on-accent"

	// searchClass is the palette trigger dressed as the top bar's search
	// field: the Google-apps shape, and the one search surface on every
	// pointer (the coarse-pointer icon button it used to be).
	searchClass = "wp-palette-open flex h-10 min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-full border border-line bg-surface-2 px-3.5 text-start text-muted transition-colors duration-(--dur-fast) hover:border-line-strong hover:text-ink desk:max-w-2xl"
	searchLabel = "max-[480px]:hidden truncate text-sm"
	searchHint  = "ms-auto hidden rounded-full border border-line bg-surface px-2 py-0.5 text-xs text-muted desk:inline"

	// headerActionsClass hosts the shell's JS-created pills (call badge,
	// missed count, agent mode) and the bar's controls.
	headerActionsClass = "wp-header-actions ms-auto flex min-w-0 items-center gap-2"

	// themeToggleClass: shell.js writes the mode into the button's span.
	themeToggleClass       = "wp-theme-toggle inline-flex h-8 shrink-0 cursor-pointer items-center gap-1 rounded-full border border-line bg-surface-2 px-3 text-sm text-muted transition-colors duration-(--dur-fast) hover:border-accent hover:text-ink"
	themeTogglePrefixClass = "max-desk:hidden"

	// newButtonClass is the bar's primary action: the round accent "+" that
	// opens the new-call / new-message menu (the Google-apps create button).
	newButtonClass = "wp-new inline-flex size-10 shrink-0 cursor-pointer items-center justify-center rounded-full border-0 bg-accent text-on-accent transition-colors duration-(--dur-fast) hover:bg-accent-strong active:scale-95"
	// newMenuClass places the native popover under the bar's trailing edge.
	// The UA sheet hides a closed popover with `display: none`; an author
	// `flex` would beat it (author origin wins) and leave the menu always
	// open, so the display rides the :popover-open hook and the insets are
	// reset (the UA centres a popover with inset + auto margins).
	newMenuClass = "wp-new-menu hidden w-60 flex-col gap-1 rounded-2xl border border-line bg-surface p-2 text-ink shadow-overlay [&:popover-open]:flex [inset:auto] [inset-block-start:calc(var(--header-h)+0.25rem)] [inset-inline-end:1.5rem]"
	newItemClass = "flex w-full cursor-pointer items-center gap-3 rounded-full border-0 bg-transparent px-4 py-2.5 text-start text-sm text-ink transition-colors duration-(--dur-fast) hover:bg-ink/6 focus-visible:bg-ink/6"

	// islandToggleClass collapses the phone column (desk only).
	islandToggleClass = "wp-icon-toggle hidden h-8 cursor-pointer items-center justify-center gap-1 rounded-full border border-transparent bg-transparent px-2 text-sm text-muted transition-colors duration-(--dur-fast) hover:border-line-strong hover:bg-surface-2 hover:text-ink desk:inline-flex"
	islandHideClass   = "wp-island-toggle-hide inline-flex items-center island-collapsed:hidden"
	islandShowClass   = "wp-island-toggle-show hidden island-collapsed:inline-flex"
	islandLabelClass  = "wp-island-toggle-label whitespace-nowrap"

	// railClass is the sidebar: on phones its box leaves the flow (the SAME
	// nav becomes the fixed bottom bar), on desk it runs the viewport's full
	// height at the left edge.
	railClass = "wp-rail contents desk:sticky desk:top-0 desk:row-span-2 desk:row-start-1 desk:col-start-1 desk:flex desk:h-dvh desk:flex-col desk:self-start desk:py-3"
	// railToggleClass expands the icon rail (wide up only: below 1200px the
	// layout could not keep the promise).
	railToggleClass = "wp-rail-toggle mt-auto hidden cursor-pointer items-center gap-2 rounded-full border border-transparent bg-transparent font-[inherit] text-muted transition-colors duration-(--dur-fast) hover:bg-ink/6 hover:text-ink wide:inline-flex wide:h-10 wide:rail-wide:justify-start wide:rail-wide:px-3 wide:rail-wide:text-sm wide:rail-icon:justify-center wide:rail-icon:px-0"
	railHideClass   = "wp-rail-toggle-hide hidden items-center wide:rail-wide:inline-flex"
	railShowClass   = "wp-rail-toggle-show hidden items-center wide:rail-icon:inline-flex"
	railLabelClass  = "wp-rail-toggle-label hidden whitespace-nowrap wide:rail-wide:inline"

	// railNavClass is one nav, two shapes: the phone-width fixed bottom bar
	// (the active entry's icon over caption, the others icons; the
	// home-indicator-safe inset) and the desk rail.
	railNavClass = "wp-nav z-90 flex flex-col gap-5 max-desk:fixed max-desk:start-0 max-desk:end-0 max-desk:bottom-0 max-desk:flex-row max-desk:justify-around max-desk:gap-0.5 max-desk:border-t max-desk:border-line max-desk:bg-surface/94 max-desk:px-2 max-desk:pt-1.5 max-desk:pb-[calc(0.375rem+env(safe-area-inset-bottom,0px))] max-desk:shadow-[0_-6px_24px_rgb(3_10_12/30%)] max-desk:backdrop-blur-xl desk:flex-1 desk:overflow-y-auto desk:px-2"

	navGroupClass      = "wp-nav-group flex flex-col gap-0.5 max-desk:contents"
	navSystemClass     = "desk:mt-auto"
	navPhoneGroupClass = "wp-nav-group wp-nav-phone-group flex flex-col gap-0.5 max-desk:contents desk:mb-4 desk:border-b desk:border-line desk:pb-3"
	// navGroupLabelClass: the section captions show on the wide rail only
	// (the icon rail and the bottom bar have no room for them).
	navGroupLabelClass = "wp-nav-group-label hidden m-0 mb-1 ps-3 text-micro font-bold uppercase tracking-[0.09em] text-muted/85 wide:rail-wide:block"

	// navItemClass is the rail item in all three shapes: bottom-bar slot
	// (flex-1, wider when active, micro caption), icon rail (a pill the
	// width of the rail) and wide rail (a row). The active state rides
	// aria-current, which shell.js already mirrors at swap time, so no
	// class toggle is needed for the look.
	navItemClass = "relative flex w-full min-w-0 cursor-pointer flex-col items-center justify-center gap-1 rounded-full border-0 bg-transparent no-underline transition-colors duration-(--dur-fast) max-desk:flex-1 max-desk:min-h-[52px] max-desk:px-0.5 max-desk:py-1.5 max-desk:text-micro max-desk:font-semibold max-desk:leading-tight desk:px-1 desk:py-2 desk:text-xs desk:font-medium desk:rail-icon:h-14 desk:max-wide:h-14 wide:rail-wide:h-10 wide:rail-wide:flex-row wide:rail-wide:justify-start wide:rail-wide:gap-2.5 wide:rail-wide:px-3 wide:rail-wide:text-sm text-muted hover:bg-ink/6 hover:text-ink aria-[current=page]:bg-accent-soft aria-[current=page]:text-accent-strong active:scale-[0.97] max-desk:aria-[current=page]:flex-[3]"
	navIconClass = "wp-icon max-desk:size-5 desk:rail-icon:size-6 desk:max-wide:size-6 wide:rail-wide:size-4"
	// navLabelClass: on phones only the active entry's caption is visible
	// (sr-only elsewhere, so the name stays in the accessible name) and its
	// slot is three times as wide, which holds every caption at 375px; a
	// caption is sized by fit-content, so max-w-full lets a long label
	// ellipsize inside a narrower slot or rail.
	navLabelClass = "wp-nav-label max-w-full min-w-0 overflow-hidden text-ellipsis whitespace-nowrap max-desk:sr-only max-desk:[[aria-current=page]_&]:not-sr-only"
	navBadgeClass = "wp-nav-badge ms-auto inline-flex items-center justify-center rounded-full bg-accent px-1.5 text-[0.68em] leading-none font-bold text-on-accent tabular-nums max-desk:absolute max-desk:top-0.5 max-desk:end-[12%] max-desk:ms-0 max-desk:h-4 max-desk:min-w-4 max-desk:px-1 desk:rail-icon:absolute desk:rail-icon:top-0.5 desk:rail-icon:end-2 desk:rail-icon:ms-0 desk:rail-icon:h-4 desk:rail-icon:min-w-4 desk:rail-icon:px-1 desk:max-wide:absolute desk:max-wide:top-0.5 desk:max-wide:end-2 desk:max-wide:ms-0 desk:max-wide:h-4 desk:max-wide:min-w-4 desk:max-wide:px-1"

	// mainColClass: the workspace column, capped and centred, a query
	// container for everything inside the tabs.
	mainColClass = "wp-main-col flex w-full min-w-0 flex-1 flex-col gap-4 max-desk:px-3.5 desk:col-start-2 desk:row-start-2 desk:mx-auto desk:max-w-(--content-max) desk:pt-4 [container-name:tabcol] [container-type:inline-size]"

	// islandClass: the phone column. On desk the dock sits at the END of its
	// track like a call panel and stays in view while the workspace scrolls;
	// its height is capped to the space under the bar so a live call's tall
	// card never runs its own head off-screen.
	islandClass = "wp-island min-w-0 [contain:inline-size] max-desk:mx-3.5 max-desk:mb-22 desk:col-start-3 desk:row-start-2 desk:sticky desk:bottom-6 desk:max-h-[calc(100dvh-5.5rem)] desk:self-end desk:overflow-y-auto desk:[scrollbar-width:thin]"
)
