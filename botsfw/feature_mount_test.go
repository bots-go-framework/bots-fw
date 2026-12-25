package botsfw

import (
	"strings"
	"testing"

	"github.com/bots-go-framework/bots-fw/botinput"
)

func TestValidateFeatureMounts(t *testing.T) {
	valid := []FeatureMount{
		{ID: "home", Mode: FeatureMountDedicated, Commands: []CommandOwnership{{Code: "dashboard", InputTypes: []botinput.Type{botinput.TypeText}}}},
		{ID: "debtus", Mode: FeatureMountEmbedded, Namespace: "debtus", Navigator: "space", Capabilities: []CapabilityID{"receipts"}, Commands: []CommandOwnership{{Code: "debtus_receipt", InputTypes: []botinput.Type{botinput.TypeCallbackQuery}}}},
	}
	if err := ValidateFeatureMounts(valid); err != nil {
		t.Fatalf("valid mounts: %v", err)
	}

	for name, mounts := range map[string][]FeatureMount{
		"duplicate ID": {
			valid[0], {ID: "home", Mode: FeatureMountDedicated},
		},
		"embedded namespace required": {
			{ID: "debtus", Mode: FeatureMountEmbedded},
		},
		"duplicate command": {
			{ID: "one", Mode: FeatureMountDedicated, Commands: []CommandOwnership{{Code: "open", InputTypes: []botinput.Type{botinput.TypeText}}}},
			{ID: "two", Mode: FeatureMountEmbedded, Namespace: "two", Commands: []CommandOwnership{{Code: "open", InputTypes: []botinput.Type{botinput.TypeText}}}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := ValidateFeatureMounts(mounts); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestValidateFeatureMountsErrorsNameTheConflict(t *testing.T) {
	err := ValidateFeatureMounts([]FeatureMount{
		{ID: "one", Mode: FeatureMountEmbedded, Namespace: "shared"},
		{ID: "two", Mode: FeatureMountEmbedded, Namespace: "shared"},
	})
	if err == nil || !strings.Contains(err.Error(), "shared") {
		t.Fatalf("expected namespace conflict, got %v", err)
	}
}

func TestNewFeatureRegistry_Errors(t *testing.T) {
	texts := []botinput.Type{botinput.TypeText}
	for want, change := range map[string]func(mount *FeatureMount){
		"feature mount ID is required":                                 func(m *FeatureMount) { m.ID = " " },
		`feature "debts" has invalid mount mode "floating"`:            func(m *FeatureMount) { m.Mode = "floating" },
		`feature "debts" has command ownership with an empty code`:     func(m *FeatureMount) { m.Commands[0].Code = "" },
		`feature "debts" command "receipt" has no input types`:         func(m *FeatureMount) { m.Commands[0].InputTypes = nil },
		`feature "debts" command "receipt" has an empty alias`:         func(m *FeatureMount) { m.Commands[0].Aliases = []CommandCode{""} },
		`command "receipt" has an empty callback namespace`:            func(m *FeatureMount) { m.Commands[0].CallbackNamespaces = []string{" "} },
		`cannot claim reserved host command "home"`:                    func(m *FeatureMount) { m.Commands[0].Aliases = []CommandCode{ReservedHomeCommand} },
		`callback namespace "taken" is owned by both features "other"`: func(m *FeatureMount) { m.Commands[0].CallbackNamespaces = []string{"taken"} },
		`is owned by both features "other" and "debts"`:                func(m *FeatureMount) { m.Commands[0].Code = "open" },
	} {
		t.Run(want, func(t *testing.T) {
			other := FeatureMount{ID: "other", Mode: FeatureMountDedicated, Commands: []CommandOwnership{
				{Code: "open", InputTypes: texts, CallbackNamespaces: []string{"taken"}},
			}}
			mount := FeatureMount{ID: "debts", Mode: FeatureMountDedicated, Commands: []CommandOwnership{
				{Code: "receipt", InputTypes: texts, Aliases: []CommandCode{"bill"}, CallbackNamespaces: []string{"receipts"}},
			}}
			registry, err := NewFeatureRegistry(other, mount)
			if err != nil || len(registry.Mounts()) != 2 {
				t.Fatalf("valid mounts: %v, %v", registry, err)
			}
			registry.Mounts()[0].ID = "changed"
			if registry.Mounts()[0].ID != "other" {
				t.Error("Mounts() exposes the registry's own slice")
			}
			change(&mount)
			if _, err = NewFeatureRegistry(other, mount); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("error = %v, want it to contain %q", err, want)
			}
		})
	}
}
