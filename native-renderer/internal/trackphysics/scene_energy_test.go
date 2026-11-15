package trackphysics

import (
	"math"
	"testing"
)

func TestSceneLowRestitutionLosesEnergyOnPassiveImpact(t *testing.T) {
	const restitution = 0.26
	s := physicsFixture()
	s.FPS, s.StepHz, s.Substeps = 120, 480, 16
	s.Bodies[0].Restitution = restitution
	s.Rails[0].Restitution = restitution
	result, err := BakeScene(s)
	if err != nil {
		t.Fatal(err)
	}
	impact, rebound := 0.0, 0.0
	impacted := false
	for _, f := range result.Frames {
		p := f.Poses[0]
		if !impacted {
			if p.VY < 0 {
				impact = math.Max(impact, -p.VY)
			}
			if p.VY > 1 {
				impacted = true
				rebound = p.VY
			}
		}
	}
	ratio := rebound * rebound / (impact * impact)
	if !impacted || impact < 400 || ratio > .09 || ratio < .03 {
		t.Fatalf("passive bounce retained unexpected normal kinetic energy: %.4f", ratio)
	}
	end := result.Frames[len(result.Frames)-1].Poses[0]
	if math.Abs(end.VY) > .1 {
		t.Fatal("unpowered ball did not lose its remaining motion")
	}
	t.Logf("impact speed %.2f, rebound %.2f; retained normal kinetic energy %.2f%%", impact, rebound, 100*ratio)
}
