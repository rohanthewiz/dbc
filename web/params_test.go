package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rohanthewiz/dbc/userdata"
	"github.com/rohanthewiz/dbc/workspace"
)

// A run and an explain of a statement with parameters are answered with the
// form, then run with what the page sends, which is kept beside its console.
func TestRunAsksForValues(t *testing.T) {
	e, dir := consoleEnv(t)
	id, s := e.connected()
	body := func(more map[string]any) string {
		m := map[string]any{"buffer": "SELECT :word AS w", "console": map[string]string{"host": "memory", "database": "demo-sqlite", "name": "reports"}}
		for k, v := range more {
			m[k] = v
		}
		b, _ := json.Marshal(m)
		return string(b)
	}
	path := "/api/v1/ws/" + id
	for _, what := range []string{"/run", "/explain"} {
		env := e.api("POST", path+what, body(nil), 409)
		if env.Params == nil || len(env.Params.Fields) != 1 || env.Params.Fields[0] != (workspace.ParamField{Key: ":word", Label: ":word"}) {
			t.Fatalf("%s answered %+v", what, env.Params)
		}
	}
	e.api("POST", path+"/run", body(map[string]any{"values": map[string]string{":word": "O'Brien"}}), 200)
	s.await(t, "run")
	st := decodeData[wsState](t, e.api("GET", path, "", 200))
	if len(st.ResultTabs) != 1 || st.ResultTabs[0].Values != ":word = O'Brien" {
		t.Errorf("the tab: %+v", st.ResultTabs)
	}
	file := strings.TrimSuffix(userdata.ConsolePath(dir, userdata.ConsoleDB{Host: "memory", Database: "demo-sqlite"}, "reports"), ".sql") + ".values.json"
	if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("the values' file: %v %v", fi, err)
	}
	if env := e.api("POST", path+"/run", body(nil), 409); env.Params.Fields[0].Value != "O'Brien" {
		t.Errorf("the next time: %+v", env.Params)
	}

	// a console that is no console's name keeps nothing anywhere
	e.api("POST", path+"/run", body(map[string]any{"values": map[string]string{":word": "x"},
		"console": map[string]string{"host": "..", "database": "..", "name": "../../evil"}}), 200)
	s.await(t, "run")
	n := 0
	_ = filepath.WalkDir(filepath.Dir(dir), func(p string, d os.DirEntry, _ error) error {
		if strings.HasSuffix(p, ".values.json") {
			n++
		}
		return nil
	})
	if n != 1 {
		t.Errorf("%d files of values", n)
	}
}
