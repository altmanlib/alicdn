package main

import (
	"testing"
)

func TestNormalizeAccounts_legacyDefaultKeyWithLabel(t *testing.T) {
	accounts := map[string]AccountConfig{
		"default": {Name: "jeep", AccessKeyId: "a", AccessKeySecret: "b", Region: "cn-hangzhou"},
		"arsk":    {Name: "arsk", AccessKeyId: "c", AccessKeySecret: "d", Region: "cn-hangzhou"},
	}
	got, changed := normalizeAccounts(accounts)
	if !changed {
		t.Fatal("expected migration change")
	}
	if _, ok := got["default"]; ok {
		t.Fatal("legacy key default should be renamed away")
	}
	if !got["jeep"].Default || got["jeep"].Name != "jeep" {
		t.Fatalf("expected jeep as default: %+v", got["jeep"])
	}
	if got["arsk"].Default {
		t.Fatal("arsk must not be default")
	}
}

func TestNormalizeAccounts_legacyDefaultKeyOnly(t *testing.T) {
	accounts := map[string]AccountConfig{
		"default": {Name: "default", AccessKeyId: "a", AccessKeySecret: "b"},
	}
	got, changed := normalizeAccounts(accounts)
	if !changed || !got["default"].Default {
		t.Fatalf("key default stays, marked default: changed=%v %+v", changed, got["default"])
	}
}

func TestNormalizeAccounts_singleAccount(t *testing.T) {
	accounts := map[string]AccountConfig{
		"jeep": {Name: "jeep", AccessKeyId: "a", AccessKeySecret: "b"},
	}
	got, changed := normalizeAccounts(accounts)
	if !changed || !got["jeep"].Default {
		t.Fatalf("single account should become default, changed=%v default=%v", changed, got["jeep"].Default)
	}
}

func TestPickAccount(t *testing.T) {
	accounts := map[string]AccountConfig{
		"jeep": {Name: "jeep", Default: true, AccessKeyId: "1"},
		"arsk": {Name: "arsk", AccessKeyId: "2"},
	}

	a, err := pickAccount(accounts, "")
	if err != nil || a.Name != "jeep" {
		t.Fatalf("empty request should pick default: %+v %v", a, err)
	}

	a, err = pickAccount(accounts, "arsk")
	if err != nil || a.Name != "arsk" {
		t.Fatalf("explicit name: %+v %v", a, err)
	}

	_, err = pickAccount(accounts, "nope")
	if err == nil {
		t.Fatal("missing account should error")
	}

	accounts["arsk"] = AccountConfig{Name: "arsk", Default: true}
	_, err = pickAccount(accounts, "")
	if err == nil {
		t.Fatal("multiple defaults should error")
	}
}

func TestMarkDefault(t *testing.T) {
	accounts := map[string]AccountConfig{
		"jeep": {Name: "jeep", Default: true},
		"arsk": {Name: "arsk"},
	}
	if err := markDefault(accounts, "arsk"); err != nil {
		t.Fatal(err)
	}
	if accounts["jeep"].Default || !accounts["arsk"].Default {
		t.Fatalf("only arsk should be default: %+v", accounts)
	}
}
