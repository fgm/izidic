package izidic_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/fgm/izidic"
	"github.com/google/go-cmp/cmp"
)

func TestRecorderEdges(t *testing.T) {
	dic := izidic.NewRecorder()
	dic.Store("db", "primary")
	dic.Store("dsn", "localhost")
	dic.Register("db", func(c izidic.Container) (any, error) {
		return c.Param("dsn")
	})
	dic.Register("app", func(c izidic.Container) (any, error) {
		c.MustService("db")
		c.MustParam("db")
		return c.Service("db")
	})
	dic.Freeze()
	if got := dic.Edges(); len(got) != 0 {
		t.Fatalf("unexpected edges before resolution: %v", got)
	}
	if got := dic.MustService("app"); got != "localhost" {
		t.Fatalf("got %v, want localhost", got)
	}

	want := map[string][]string{
		"app": {"param:db", "service:db"},
		"db":  {"param:dsn"},
	}
	got := dic.Edges()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatal(diff)
	}
	got["app"][0] = "changed"
	delete(got, "db")
	if diff := cmp.Diff(want, dic.Edges()); diff != "" {
		t.Fatalf("modifying the snapshot affected the recorder: %s", diff)
	}
}

func TestRecorderFailedLookup(t *testing.T) {
	dic := izidic.NewRecorder()
	dic.Register("app", func(c izidic.Container) (any, error) {
		return c.Service("missing")
	})
	if _, err := dic.Service("app"); err == nil || !strings.Contains(err.Error(), "service not found") {
		t.Fatalf("expected missing service error, got %v", err)
	}
	want := map[string][]string{"app": {"service:missing"}}
	if diff := cmp.Diff(want, dic.Edges()); diff != "" {
		t.Fatal(diff)
	}
}

func TestRecorderConcurrentLookups(t *testing.T) {
	dic := izidic.NewRecorder()
	dic.Store("a", 1)
	dic.Store("b", 2)
	dic.Register("app", func(c izidic.Container) (any, error) {
		var wg sync.WaitGroup
		for _, name := range []string{"a", "b"} {
			wg.Add(1)
			go func(name string) {
				defer wg.Done()
				c.MustParam(name)
				dic.Edges()
			}(name)
		}
		wg.Wait()
		return true, nil
	})
	dic.Freeze()
	dic.MustService("app")
	want := map[string][]string{"app": {"param:a", "param:b"}}
	if diff := cmp.Diff(want, dic.Edges()); diff != "" {
		t.Fatal(diff)
	}
}
