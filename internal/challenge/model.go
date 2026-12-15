package challenge

// Domain represents a Google Cloud ACE exam topic area.
type Domain string

const (
	DomainConfig   Domain = "config"
	DomainIAM      Domain = "iam"
	DomainCompute  Domain = "compute"
	DomainGKE      Domain = "gke"
	DomainVPC      Domain = "vpc"
	DomainStorage  Domain = "storage"
	DomainBigQuery Domain = "bigquery"
	DomainCloudRun Domain = "cloudrun"
)

// DomainInfo holds display metadata for a domain.
type DomainInfo struct {
	ID          Domain
	Name        string
	ShortDesc   string
	PrimaryCLIs string
}

// AllDomains returns all ACE domains in menu display order.
func AllDomains() []DomainInfo {
	return []DomainInfo{
		{ID: DomainConfig, Name: "Configuração & SDK", ShortDesc: "Perfis, projeto padrão, região/zona e auth", PrimaryCLIs: "gcloud"},
		{ID: DomainIAM, Name: "IAM & Segurança", ShortDesc: "Roles, policy bindings e service accounts", PrimaryCLIs: "gcloud iam"},
		{ID: DomainCompute, Name: "Compute Engine", ShortDesc: "VMs, templates, MIGs, snapshots e SSH", PrimaryCLIs: "gcloud compute"},
		{ID: DomainGKE, Name: "GKE & Kubernetes", ShortDesc: "Clusters GKE, credenciais e kubectl", PrimaryCLIs: "gcloud / kubectl"},
		{ID: DomainVPC, Name: "Networking & VPC", ShortDesc: "Redes custom, subnets, firewall e IPs", PrimaryCLIs: "gcloud compute"},
		{ID: DomainStorage, Name: "Cloud Storage", ShortDesc: "Buckets, cópia, sync, versionamento e lifecycle", PrimaryCLIs: "gcloud storage / gsutil"},
		{ID: DomainBigQuery, Name: "BigQuery", ShortDesc: "Datasets, load de dados, queries e export", PrimaryCLIs: "bq"},
		{ID: DomainCloudRun, Name: "Cloud Run & Serverless", ShortDesc: "Deploy, tráfego, Cloud Functions e App Engine", PrimaryCLIs: "gcloud run / functions"},
	}
}

// DomainName returns the friendly display name for a domain.
func DomainName(d Domain) string {
	for _, info := range AllDomains() {
		if info.ID == d {
			return info.Name
		}
	}
	return string(d)
}

// PositionalRule describes a required positional token (subcommand or argument).
type PositionalRule struct {
	// Accepted holds one or more valid values for this positional slot.
	Accepted []string
	// CaseInsensitive allows case-insensitive matching.
	CaseInsensitive bool
	// Label is shown in feedback when this positional is missing or wrong.
	Label string
}

// FlagRule describes an expected or optional CLI flag.
type FlagRule struct {
	// Names lists all valid flag spellings (e.g. "--namespace", "-n").
	// Names[0] is the canonical spelling used in feedback messages.
	Names []string
	// Required indicates the flag must be present.
	Required bool
	// Boolean indicates the flag does not consume the following argument.
	Boolean bool
	// Values lists accepted values (for non-boolean flags).
	// If empty and not Boolean, any non-empty value is accepted.
	Values []string
	// CommaSet compares comma-separated items ignoring order (e.g. tcp:80,tcp:443).
	CommaSet bool
	// CaseInsensitive compares values case-insensitively.
	CaseInsensitive bool
}

// CommandSpec defines one valid command structure for solving a challenge.
type CommandSpec struct {
	Binary      string
	Positionals []PositionalRule
	Flags       []FlagRule
}

// Challenge represents a single ACE CLI training scenario.
type Challenge struct {
	ID          string
	Domain      Domain
	Difficulty  string
	Title       string
	Prompt      string
	Hints       []string
	Explanation string
	Canonical   string
	Accepted    []CommandSpec
}

// Pos creates a PositionalRule accepting one or more exact values.
func Pos(values ...string) PositionalRule {
	label := ""
	if len(values) > 0 {
		label = values[0]
	}
	return PositionalRule{Accepted: values, Label: label}
}

// PosCI creates a case-insensitive PositionalRule.
func PosCI(values ...string) PositionalRule {
	label := ""
	if len(values) > 0 {
		label = values[0]
	}
	return PositionalRule{Accepted: values, CaseInsensitive: true, Label: label}
}
