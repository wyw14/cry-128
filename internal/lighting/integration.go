package lighting

import "github.com/wyw14/metrosmoke/internal/model"

func MergeProof(base model.Proof, light model.Proof) model.Proof {
	base.LightReady = light.LightReady
	if base.Source == "" {
		base.Source = light.Source
	}
	return base
}

func RequiresPower(power model.PowerState, proof model.Proof) bool {
	return power.Ready && proof.LightReady
}

func SafetyLabel(proof model.Proof) string {
	if proof.Complete() {
		return "ready"
	}
	return "blocked"
}
