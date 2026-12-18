package gitlab

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListProjectsWithoutNamespace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"id":1,"path":"app","namespace":null},{"id":2,"path":"web","namespace":{"full_path":"org/team","kind":"group"}}]`)
	}))
	defer server.Close()
	client, err := NewClient(&Config{BaseURL: server.URL, Token: "test"})
	if err != nil {
		t.Fatal(err)
	}
	projects, err := client.ListProjects()
	if err != nil || len(projects) != 2 || projects[0].Namespace != "" || projects[1].Namespace != "org/team" {
		t.Fatalf("projects: %v %v", projects, err)
	}
}
