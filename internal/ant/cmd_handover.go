package ant

import (
	"flag"
	"fmt"
)

// Handover handles 'ant handover', 'ant handover create' and
// 'ant handover export'.
//
// With no arguments it prints the newest handover entry in full, the same
// shape as 'ant show', and marks it shown so the session can append to it.
// "Newest" is by created_at, not by following supersedes links, so a chain
// that was linked wrongly by hand can't hide the current note.
//
// 'ant handover create' takes the same flags as 'ant add', with the kind set
// to handover and the previous handover (if any) superseded automatically.
//
// 'ant handover export' prints the newest handover as markdown, the same as
// 'ant export <id>', for a person to read. Unlike the bare form it does not
// mark the entry shown: a person reading it is not a session picking it up.
func (a *App) Handover(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "create":
			return a.handoverCreate(args[1:])
		case "export":
			return a.handoverExport(args[1:])
		}
	}

	if err := a.parseHandoverFlags("handover", args); err != nil {
		return err
	}
	store, latest, err := a.requireLatestHandover()
	if err != nil {
		return err
	}
	prefix, _, err := store.GetPrefix()
	if err != nil {
		return err
	}
	entry, err := store.ShowEntry(prefix, latest)
	if err != nil {
		return err
	}
	if err := store.MarkShown(latest); err != nil {
		return err
	}
	return a.writeJSON(entry)
}

// handoverExport runs 'ant export' on the newest handover.
func (a *App) handoverExport(args []string) error {
	if err := a.parseHandoverFlags("handover export", args); err != nil {
		return err
	}
	_, latest, err := a.requireLatestHandover()
	if err != nil {
		return err
	}
	return a.Export([]string{latest})
}

// parseHandoverFlags parses the flags of the forms that take none, so that
// --help prints the usage and anything else is refused.
func (a *App) parseHandoverFlags(name string, args []string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	fs.Usage = func() {
		fmt.Fprintln(a.Stderr, "usage: ant handover")
		fmt.Fprintln(a.Stderr, "  Print the newest handover entry in full.")
		fmt.Fprintln(a.Stderr, "usage: ant handover create <add flags>")
		fmt.Fprintln(a.Stderr, "  Add a handover entry that supersedes the previous one. Takes the")
		fmt.Fprintln(a.Stderr, "  same flags as 'ant add' except --kind and --supersedes.")
		fmt.Fprintln(a.Stderr, "usage: ant handover export")
		fmt.Fprintln(a.Stderr, "  Print the newest handover as markdown, like 'ant export <id>'.")
	}
	if err := a.parseFlags(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return NewError(CodeUsage, "usage: ant handover [create <add flags> | export]")
	}
	return nil
}

// requireLatestHandover returns the store and the newest handover's public
// id, or a not-found error naming how to write one.
func (a *App) requireLatestHandover() (*Store, string, error) {
	store, _, err := a.requireInitialised()
	if err != nil {
		return nil, "", err
	}
	latest, err := latestHandover(store)
	if err != nil {
		return nil, "", err
	}
	if latest == "" {
		return nil, "", NewError(CodeNotFound, "no handover recorded, write one with: ant handover create --body @file.md")
	}
	return store, latest, nil
}

// handoverCreate runs 'ant add' with the kind and supersedes link filled in.
// --kind and --supersedes are refused rather than overridden, since either
// would quietly break the chain the command exists to keep.
func (a *App) handoverCreate(args []string) error {
	// Help goes straight to add's usage, before the initialised check below,
	// so it works in a project with no database yet. Only the first argument
	// is checked: scanning them all would misread a value such as '--title -h'.
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		return a.Add(args)
	}

	args, err := canonicaliseAliases(args)
	if err != nil {
		return err
	}
	for _, tok := range args {
		if tok == "--" {
			break
		}
		name, _, isFlag := splitFlagToken(tok)
		if isFlag && (name == "kind" || name == "supersedes") {
			return NewError(CodeUsage, "ant handover create sets --%s itself; use 'ant add' for anything else", name)
		}
	}

	store, _, err := a.requireInitialised()
	if err != nil {
		return err
	}
	previous, err := latestHandover(store)
	if err != nil {
		return err
	}

	addArgs := []string{"--kind", KindHandover}
	if previous != "" {
		addArgs = append(addArgs, "--supersedes", previous)
	}
	return a.Add(append(addArgs, args...))
}

// latestHandover returns the public id of the newest handover entry, or ""
// if there are none.
func latestHandover(store *Store) (string, error) {
	entries, err := store.ListEntries(ListFilter{Kind: KindHandover})
	if err != nil {
		return "", err
	}
	if len(entries) == 0 {
		return "", nil
	}
	return entries[0].PublicID, nil
}
