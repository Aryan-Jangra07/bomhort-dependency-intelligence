package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestNewestPerProject(t *testing.T) {
	keys := []string{
		"argo/3.3.14/argo_3_3_14_spdx.json",
		"argo/3.4.0/argo_3_4_0_spdx.json",
		"argo/3.4.0/argo_3_4_0_cbom.json",
		"argo/argo-workflows/4.1.4/argo_argo-workflows_4_1_4_spdx.json",
		"_bomhort/originals/x/y_spdx.json",
		"dapr/1.16.11/dapr_1_16_11_spdx.json",
		"dapr/main/dapr_main_spdx.json",
	}
	want := []string{"argo/3.4.0/argo_3_4_0_spdx.json", "dapr/1.16.11/dapr_1_16_11_spdx.json"}
	if got := NewestPerProject(keys); !reflect.DeepEqual(got, want) {
		t.Errorf("NewestPerProject = %v, want %v", got, want)
	}
}

func TestNewestPerProjectComparesNumerically(t *testing.T) {
	keys := []string{"p/1.9.0/p_spdx.json", "p/1.10.0/p_spdx.json"}
	if got := NewestPerProject(keys); len(got) != 1 || got[0] != "p/1.10.0/p_spdx.json" {
		t.Errorf("NewestPerProject = %v", got)
	}
}

func TestListBucketPagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bucket" || r.URL.Query().Get("list-type") != "2" {
			t.Errorf("unexpected request %s", r.URL)
		}
		if r.URL.Query().Get("continuation-token") == "" {
			fmt.Fprint(w, `<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>t1</NextContinuationToken><Contents><Key>a</Key></Contents><Contents><Key>b</Key></Contents></ListBucketResult>`)
			return
		}
		fmt.Fprint(w, `<ListBucketResult><IsTruncated>false</IsTruncated><Contents><Key>c</Key></Contents></ListBucketResult>`)
	}))
	defer srv.Close()
	keys, err := ListBucket(context.Background(), srv.Client(), srv.URL, "bucket")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(keys, []string{"a", "b", "c"}) {
		t.Errorf("keys = %v", keys)
	}
}
