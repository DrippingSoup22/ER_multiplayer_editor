package ui

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ncruces/zenity"

	"github.com/DrippingSoup22/ER_multiplayer_editor/internal/editor"
)

// Load opens the save at path, as the Open button does after its dialog.
func (s *State) Load(path string) {
	if s.busy {
		return
	}
	s.busy = true
	s.setStatus("Loading "+filepath.Base(path)+"...", false)
	go func() {
		f, err := openFile(path)
		s.post(func(s *State) {
			s.busy = false
			if err != nil {
				s.setStatus("Could not open "+filepath.Base(path)+": "+err.Error(), true)
				return
			}
			s.show(f, "Loaded "+filepath.Base(path)+".")
		})
	}()
}

// show makes f the open file. Every file opened stays protected from being
// overwritten for the rest of the session.
func (s *State) show(f *file, status string) {
	s.file = f
	if !slices.Contains(s.opened, f.save.Path) {
		s.opened = append(s.opened, f.save.Path)
	}
	s.setStatus(status, false)
}

// askOpen shows the native open dialog, after confirming that edits may go.
func (s *State) askOpen() {
	if s.busy {
		return
	}
	if s.file != nil && s.file.anyChange() {
		s.dialog = &dialog{title: "Open another save?", width: 440, confirm: "Open", onConfirm: s.browse,
			body: textBody(s.th, "Unsaved changes will be lost.")}
		return
	}
	s.browse()
}

// selectFile is the native open dialog; tests replace it.
var selectFile = zenity.SelectFile

func (s *State) browse() {
	s.busy = true
	go func() {
		path, err := selectFile(zenity.Title("Open a decrypted PS4 save"), zenity.FileFilters{
			{Name: "PS4 saves", Patterns: []string{"*.dat"}, CaseFold: true},
			{Name: "All files", Patterns: []string{"*"}},
		})
		s.post(func(s *State) {
			s.busy = false
			switch {
			case err == nil:
				s.Load(path)
			case !errors.Is(err, zenity.ErrCanceled):
				s.setStatus("The file dialog failed: "+err.Error(), true)
			}
		})
	}()
}

// askSave checks the edits, then shows what will change before the file dialog.
func (s *State) askSave() {
	f := s.file
	models, err := f.models()
	if err == nil {
		// Some refusals depend on the file's other rows: find them before the dialog.
		trial := bytes.Clone(f.save.BND4())
		for _, m := range models {
			if trial, err = m.Apply(trial); err != nil {
				err = fmt.Errorf("%s: %w", m.Name(), err)
				break
			}
		}
	}
	if err != nil {
		// A live problem is already in the footer, in place of the status: do not
		// leave a copy of it that would come back once it is fixed.
		if s.problem() != "" {
			s.setStatus("", false)
		} else {
			s.setStatus("Not saved: "+err.Error(), true)
		}
		return
	}
	sum := f.summarize()
	s.dialog = &dialog{title: fmt.Sprintf("Save %d %s?", len(sum.Changes), plural(len(sum.Changes), "change", "changes")), width: 720, confirm: "Choose a file...",
		body:      summaryBody(s, sum),
		onConfirm: func() { s.startSave(models) }}
}

// startSave asks for the output file and writes it; the new file then becomes
// the open one, read afresh.
func (s *State) startSave(models []editor.Model) {
	s.busy = true
	save, opened := s.file.save, slices.Clone(s.opened)
	suggested := suggestedName(save.Path, opened)
	go func() {
		out, err := zenity.SelectFileSave(zenity.Title("Save the edited file as"), zenity.Filename(suggested), zenity.ConfirmOverwrite())
		var written *file
		wrote := false
		if err == nil {
			if protected(opened, out) {
				err = errors.New("a save you opened is never overwritten: choose another file")
			} else if err = save.Write(out, models); err == nil {
				wrote = true
				written, err = openFile(out)
			}
		}
		s.post(func(s *State) {
			s.busy = false
			switch {
			case errors.Is(err, zenity.ErrCanceled):
				s.setStatus("Save cancelled.", false)
			case wrote && err != nil:
				s.setStatus(fmt.Sprintf("Saved %s, but it could not be reopened: %v", out, err), true)
			case err != nil:
				s.setStatus("Not saved: "+err.Error(), true)
			default:
				s.show(written, fmt.Sprintf("Saved %s. It is now the open file.", out))
			}
		})
	}()
}

// suggestedName is the path the save dialog starts at: the open file's folder,
// its name with "_edited" once, numbered past any file that exists or was
// opened this session.
func suggestedName(path string, opened []string) string {
	ext := filepath.Ext(path)
	name := strings.TrimSuffix(filepath.Base(path), ext)
	if i := strings.LastIndex(name, "_edited"); i >= 0 {
		name = name[:i]
	}
	for n := 1; ; n++ {
		suffix := "_edited"
		if n > 1 {
			suffix = fmt.Sprintf("_edited%d", n)
		}
		out := filepath.Join(filepath.Dir(path), name+suffix+ext)
		if _, err := os.Stat(out); err != nil && !protected(opened, out) {
			return out
		}
	}
}

// protected reports whether out is one of the files opened in this session.
func protected(opened []string, out string) bool {
	return slices.ContainsFunc(opened, func(p string) bool {
		a, errA := os.Stat(p)
		b, errB := os.Stat(out)
		if errA == nil && errB == nil {
			return os.SameFile(a, b)
		}
		return strings.EqualFold(filepath.Clean(p), filepath.Clean(out))
	})
}
