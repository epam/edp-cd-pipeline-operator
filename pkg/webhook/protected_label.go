package webhook

import (
	"errors"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	protectedLabel  = "app.edp.epam.com/edit-protection"
	deleteOperation = "delete"
	updateOperation = "update"
)

func hasProtectedLabel(obj metaV1.Object, operation string) bool {
	return slices.Contains(strings.Split(obj.GetLabels()[protectedLabel], "-"), operation)
}

func checkResourceProtectionFromModificationOnDelete(obj metaV1.Object) error {
	if hasProtectedLabel(obj, deleteOperation) {
		return errors.New("resource contains label that protects it from deletion")
	}

	return nil
}

func checkResourceProtectionFromModificationOnUpdate[S any](newObj metaV1.Object, oldSpec, newSpec S) error {
	if hasProtectedLabel(newObj, updateOperation) && !equality.Semantic.DeepEqual(oldSpec, newSpec) {
		return errors.New("resource contains label that protects it from modification")
	}

	return nil
}
