package validator

import (
	"testing"

	"gcp-cli-trainer/internal/challenge"
)

func TestAllCanonicalCommandsPassValidation(t *testing.T) {
	all := challenge.All()
	if len(all) == 0 {
		t.Fatal("challenge bank should not be empty")
	}
	seenIDs := make(map[string]bool)
	for _, ch := range all {
		if seenIDs[ch.ID] {
			t.Errorf("duplicate challenge ID: %s", ch.ID)
		}
		seenIDs[ch.ID] = true

		res := Validate(ch, ch.Canonical)
		if !res.Correct {
			t.Errorf("challenge %s canonical command failed validation: %q -> issues: %v", ch.ID, ch.Canonical, res.Feedback)
		}
	}
}

func TestSemanticEquivalences(t *testing.T) {
	tests := []struct {
		id    string
		input string
	}{
		{
			id:    "gce-01",
			input: "gcloud compute instances create --tags https-server,http-server --machine-type e2-medium --zone us-central1-a web-01",
		},
		{
			id:    "iam-02",
			input: `$ gcloud iam service-accounts create ci-deployer --display-name 'CI Deployer'`,
		},
		{
			id:    "gcs-01",
			input: "gsutil mb -c nearline -l us-central1 gs://empresa-backups-prod",
		},
		{
			id:    "gcs-02",
			input: "gsutil -m cp -r site gs://empresa-site-prod/",
		},
		{
			id:    "gcs-04",
			input: "gsutil versioning set on gs://empresa-backups-prod",
		},
		{
			id:    "gke-04",
			input: "kubectl expose deploy/api-web --target-port 8080 --port 80 --type LoadBalancer",
		},
		{
			id:    "gke-06",
			input: "kubectl rollout undo deploy api-web",
		},
		{
			id:    "vpc-03",
			input: "gcloud compute firewall-rules create allow-web --allow=tcp:443,tcp:80 --target-tags=web-server --source-ranges=0.0.0.0/0 --network=custom-vpc --quiet",
		},
		{
			id:    "bq-03",
			input: `bq query --nouse_legacy_sql 'select  count(*)  from vendas_prod.pedidos'`,
		},
		{
			id:    "run-02",
			input: "gcloud run services update-traffic checkout-api --to-revisions=checkout-api-v2=20,checkout-api-v1=80 --region us-central1",
		},
	}

	for _, tc := range tests {
		ch, ok := challenge.FindByID(tc.id)
		if !ok {
			t.Fatalf("challenge %s not found", tc.id)
		}
		res := Validate(ch, tc.input)
		if !res.Correct {
			t.Errorf("challenge %s should accept %q, got issues: %v", tc.id, tc.input, res.Feedback)
		}
	}
}

func TestValidationRejectsMistakesWithFeedback(t *testing.T) {
	ch, _ := challenge.FindByID("gce-01")

	res := Validate(ch, "gcloud compute instances create web-01 --zone=us-east1-b --machine-type=e2-medium")
	if res.Correct {
		t.Fatal("expected incorrect result for wrong zone and missing --tags")
	}
	if len(res.Feedback) < 2 {
		t.Errorf("expected at least 2 feedback items, got %v", res.Feedback)
	}

	unclosed := Validate(ch, `gcloud compute instances create "web-01`)
	if unclosed.Correct || len(unclosed.Feedback) == 0 {
		t.Errorf("expected error for unclosed quotes, got %+v", unclosed)
	}
}
