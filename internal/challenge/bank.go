package challenge

// All returns the full curated bank of Google Cloud ACE CLI challenges.
func All() []Challenge {
	return []Challenge{
		// ==================== CONFIG & SDK ====================
		{
			ID:         "cfg-01",
			Domain:     DomainConfig,
			Difficulty: "Básico",
			Title:      "Definir o projeto padrão",
			Prompt:     "Configure o gcloud CLI para usar o projeto 'prod-ecommerce-01' como padrão nas próximas operações.",
			Hints: []string{
				"Use o grupo 'gcloud config set <propriedade> <valor>'.",
				"A propriedade para definir o projeto padrão se chama 'project'.",
			},
			Explanation: "'gcloud config set project <PROJECT_ID>' define o projeto ativo na configuração atual do Cloud SDK, evitando passar --project em cada comando.",
			Canonical:   "gcloud config set project prod-ecommerce-01",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("config"), Pos("set"), Pos("project"), Pos("prod-ecommerce-01")},
				},
			},
		},
		{
			ID:         "cfg-02",
			Domain:     DomainConfig,
			Difficulty: "Básico",
			Title:      "Definir zona padrão do Compute Engine",
			Prompt:     "Defina a zona padrão do Compute Engine no gcloud para 'us-central1-a'.",
			Hints: []string{
				"Use 'gcloud config set' com a seção 'compute/'.",
				"A propriedade completa é 'compute/zone'.",
			},
			Explanation: "Propriedades fora da seção 'core' exigem o prefixo da seção, como 'compute/zone' e 'compute/region'. Muito cobrado na ACE!",
			Canonical:   "gcloud config set compute/zone us-central1-a",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("config"), Pos("set"), Pos("compute/zone"), Pos("us-central1-a")},
				},
			},
		},
		{
			ID:         "cfg-03",
			Domain:     DomainConfig,
			Difficulty: "Básico",
			Title:      "Criar nova named configuration",
			Prompt:     "Você gerencia múltiplos ambientes no GCP. Crie uma nova configuração nomeada chamada 'dev-env' no gcloud.",
			Hints: []string{
				"Use o subgrupo 'gcloud config configurations'.",
				"A ação para criar uma nova configuração é 'create'.",
			},
			Explanation: "Named configurations permitem alternar rapidamente entre contas, projetos e regiões distintos (ex: dev vs prod) usando 'gcloud config configurations create/activate'.",
			Canonical:   "gcloud config configurations create dev-env",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("config"), Pos("configurations"), Pos("create"), Pos("dev-env")},
				},
			},
		},
		{
			ID:         "cfg-04",
			Domain:     DomainConfig,
			Difficulty: "Básico",
			Title:      "Ativar uma configuração existente",
			Prompt:     "Alterne o perfil ativo do gcloud para a configuração já existente chamada 'prod-env'.",
			Hints: []string{
				"Use o subgrupo 'gcloud config configurations'.",
				"A ação para tornar uma configuração ativa é 'activate'.",
			},
			Explanation: "'gcloud config configurations activate <NOME>' troca imediatamente o contexto ativo do CLI (conta, projeto, zona/região).",
			Canonical:   "gcloud config configurations activate prod-env",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("config"), Pos("configurations"), Pos("activate"), Pos("prod-env")},
				},
			},
		},

		// ==================== IAM & SEGURANÇA ====================
		{
			ID:         "iam-01",
			Domain:     DomainIAM,
			Difficulty: "Intermediário",
			Title:      "Conceder role IAM a um usuário",
			Prompt:     "Conceda a role 'roles/viewer' ao usuário 'ana@empresa.com' no projeto 'prod-app-01'.",
			Hints: []string{
				"Use 'gcloud projects add-iam-policy-binding <PROJECT_ID>'.",
				"Informe '--member=user:ana@empresa.com' e '--role=roles/viewer'.",
			},
			Explanation: "Bindings de IAM no nível de projeto usam 'gcloud projects add-iam-policy-binding'. Lembre sempre do prefixo do principal: 'user:', 'group:' ou 'serviceAccount:'.",
			Canonical:   "gcloud projects add-iam-policy-binding prod-app-01 --member=user:ana@empresa.com --role=roles/viewer",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("projects"), Pos("add-iam-policy-binding"), Pos("prod-app-01")},
					Flags: []FlagRule{
						{Names: []string{"--member"}, Required: true, Values: []string{"user:ana@empresa.com"}},
						{Names: []string{"--role"}, Required: true, Values: []string{"roles/viewer"}},
					},
				},
			},
		},
		{
			ID:         "iam-02",
			Domain:     DomainIAM,
			Difficulty: "Básico",
			Title:      "Criar Service Account",
			Prompt:     "Crie uma service account chamada 'ci-deployer' com o nome de exibição (display name) 'CI Deployer'.",
			Hints: []string{
				"Use 'gcloud iam service-accounts create <NOME>'.",
				"Adicione a flag '--display-name=\"CI Deployer\"'.",
			},
			Explanation: "Service accounts são identidades para workloads e pipelines. O ID curto é passado como argumento posicional e o GCP gera o email '<nome>@<project-id>.iam.gserviceaccount.com'.",
			Canonical:   `gcloud iam service-accounts create ci-deployer --display-name="CI Deployer"`,
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("iam"), Pos("service-accounts"), Pos("create"), Pos("ci-deployer")},
					Flags: []FlagRule{
						{Names: []string{"--display-name"}, Required: true, Values: []string{"CI Deployer"}},
					},
				},
			},
		},
		{
			ID:         "iam-03",
			Domain:     DomainIAM,
			Difficulty: "Intermediário",
			Title:      "Vincular role a uma Service Account",
			Prompt:     "Conceda a role 'roles/storage.objectViewer' no projeto 'prod-app-01' para a service account 'ci-deployer@prod-app-01.iam.gserviceaccount.com'.",
			Hints: []string{
				"Use 'gcloud projects add-iam-policy-binding prod-app-01'.",
				"Atenção ao prefixo no --member: 'serviceAccount:' (camelCase).",
			},
			Explanation: "Na prova da ACE, uma pegadinha clássica é o prefixo 'serviceAccount:' (com 'A' maiúsculo) e usar a role de menor privilégio (ex: 'roles/storage.objectViewer' em vez de 'roles/storage.admin').",
			Canonical:   "gcloud projects add-iam-policy-binding prod-app-01 --member=serviceAccount:ci-deployer@prod-app-01.iam.gserviceaccount.com --role=roles/storage.objectViewer",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("projects"), Pos("add-iam-policy-binding"), Pos("prod-app-01")},
					Flags: []FlagRule{
						{Names: []string{"--member"}, Required: true, Values: []string{"serviceAccount:ci-deployer@prod-app-01.iam.gserviceaccount.com"}},
						{Names: []string{"--role"}, Required: true, Values: []string{"roles/storage.objectViewer"}},
					},
				},
			},
		},
		{
			ID:         "iam-04",
			Domain:     DomainIAM,
			Difficulty: "Intermediário",
			Title:      "Gerar chave JSON para Service Account",
			Prompt:     "Gere um arquivo de chave JSON chamado 'key.json' para a service account 'ci-deployer@prod-app-01.iam.gserviceaccount.com'.",
			Hints: []string{
				"Use 'gcloud iam service-accounts keys create <ARQUIVO>'.",
				"Informe qual conta receberá a chave com '--iam-account=...'.",
			},
			Explanation: "Embora Workload Identity seja preferido em produção, o comando 'gcloud iam service-accounts keys create' cai frequentemente na ACE para integração legada/externa.",
			Canonical:   "gcloud iam service-accounts keys create key.json --iam-account=ci-deployer@prod-app-01.iam.gserviceaccount.com",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("iam"), Pos("service-accounts"), Pos("keys"), Pos("create"), Pos("key.json")},
					Flags: []FlagRule{
						{Names: []string{"--iam-account"}, Required: true, Values: []string{"ci-deployer@prod-app-01.iam.gserviceaccount.com"}},
					},
				},
			},
		},
		{
			ID:         "iam-05",
			Domain:     DomainIAM,
			Difficulty: "Básico",
			Title:      "Inspecionar a política IAM do projeto",
			Prompt:     "Liste a política IAM atual (bindings de membros e roles) do projeto 'prod-app-01'.",
			Hints: []string{
				"Use o grupo 'gcloud projects'.",
				"O subcomando para consultar a política é 'get-iam-policy'.",
			},
			Explanation: "'gcloud projects get-iam-policy <PROJECT_ID>' retorna todos os bindings ativos (geralmente em YAML ou JSON com --format=json), essencial para auditoria.",
			Canonical:   "gcloud projects get-iam-policy prod-app-01",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("projects"), Pos("get-iam-policy"), Pos("prod-app-01")},
					Flags: []FlagRule{
						{Names: []string{"--format"}, Required: false},
					},
				},
			},
		},

		// ==================== COMPUTE ENGINE ====================
		{
			ID:         "gce-01",
			Domain:     DomainCompute,
			Difficulty: "Básico",
			Title:      "Criar VM com tipo e network tags",
			Prompt:     "Crie uma VM chamada 'web-01' na zona 'us-central1-a', tipo 'e2-medium', com as network tags 'http-server' e 'https-server'.",
			Hints: []string{
				"Use 'gcloud compute instances create web-01'.",
				"Use as flags '--zone', '--machine-type' e '--tags' (separadas por vírgula).",
			},
			Explanation: "Network tags ('--tags') conectam instâncias a regras de firewall específicas. A ordem das tags separadas por vírgula não importa.",
			Canonical:   "gcloud compute instances create web-01 --zone=us-central1-a --machine-type=e2-medium --tags=http-server,https-server",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("instances"), Pos("create"), Pos("web-01")},
					Flags: []FlagRule{
						{Names: []string{"--zone"}, Required: true, Values: []string{"us-central1-a"}},
						{Names: []string{"--machine-type"}, Required: true, Values: []string{"e2-medium"}},
						{Names: []string{"--tags"}, Required: true, Values: []string{"http-server,https-server"}, CommaSet: true},
					},
				},
			},
		},
		{
			ID:         "gce-02",
			Domain:     DomainCompute,
			Difficulty: "Básico",
			Title:      "Conectar via SSH a uma VM",
			Prompt:     "Abra uma sessão SSH na instância 'web-01' localizada na zona 'us-central1-a'.",
			Hints: []string{
				"O subcomando fica direto em 'gcloud compute ssh'.",
				"Informe o nome da instância e a flag '--zone=us-central1-a'.",
			},
			Explanation: "'gcloud compute ssh' gerencia automaticamente chaves SSH via metadados do projeto/OS Login e pode usar túnel IAP (--tunnel-through-iap) quando não há IP externo.",
			Canonical:   "gcloud compute ssh web-01 --zone=us-central1-a",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("ssh"), Pos("web-01")},
					Flags: []FlagRule{
						{Names: []string{"--zone"}, Required: true, Values: []string{"us-central1-a"}},
					},
				},
			},
		},
		{
			ID:         "gce-03",
			Domain:     DomainCompute,
			Difficulty: "Intermediário",
			Title:      "Criar Instance Template",
			Prompt:     "Crie um instance template chamado 'web-tpl' usando machine type 'e2-small' e a tag 'http-server'.",
			Hints: []string{
				"Use 'gcloud compute instance-templates create <NOME>'.",
				"Informe '--machine-type=e2-small' e '--tags=http-server'.",
			},
			Explanation: "Instance templates são recursos globais e imutáveis usados como molde para Managed Instance Groups (MIGs).",
			Canonical:   "gcloud compute instance-templates create web-tpl --machine-type=e2-small --tags=http-server",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("instance-templates"), Pos("create"), Pos("web-tpl")},
					Flags: []FlagRule{
						{Names: []string{"--machine-type"}, Required: true, Values: []string{"e2-small"}},
						{Names: []string{"--tags"}, Required: true, Values: []string{"http-server"}},
					},
				},
			},
		},
		{
			ID:         "gce-04",
			Domain:     DomainCompute,
			Difficulty: "Avançado",
			Title:      "Configurar autoscaling em MIG",
			Prompt:     "Configure autoscaling no Managed Instance Group 'web-mig' (zona 'us-central1-a') com mínimo de 2 réplicas, máximo de 10 réplicas e alvo de CPU de 0.7.",
			Hints: []string{
				"Use 'gcloud compute instance-groups managed set-autoscaling web-mig'.",
				"Flags: '--zone', '--min-num-replicas', '--max-num-replicas' e '--target-cpu-utilization'.",
			},
			Explanation: "Autoscaling em MIGs é configurado com 'instance-groups managed set-autoscaling'. O alvo de CPU é expresso como decimal entre 0 e 1 (ex: 0.7 = 70%).",
			Canonical:   "gcloud compute instance-groups managed set-autoscaling web-mig --zone=us-central1-a --min-num-replicas=2 --max-num-replicas=10 --target-cpu-utilization=0.7",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("instance-groups"), Pos("managed"), Pos("set-autoscaling"), Pos("web-mig")},
					Flags: []FlagRule{
						{Names: []string{"--zone"}, Required: true, Values: []string{"us-central1-a"}},
						{Names: []string{"--min-num-replicas"}, Required: true, Values: []string{"2"}},
						{Names: []string{"--max-num-replicas"}, Required: true, Values: []string{"10"}},
						{Names: []string{"--target-cpu-utilization"}, Required: true, Values: []string{"0.7", "0.70"}},
					},
				},
			},
		},
		{
			ID:         "gce-05",
			Domain:     DomainCompute,
			Difficulty: "Intermediário",
			Title:      "Criar snapshot de disco persistente",
			Prompt:     "Crie um snapshot chamado 'web-disk-snap' a partir do disco 'web-01' localizado na zona 'us-central1-a'.",
			Hints: []string{
				"Use 'gcloud compute snapshots create <NOME_SNAPSHOT>'.",
				"Você pode usar '--source-disk=web-01' e '--source-disk-zone=us-central1-a' (ou 'gcloud compute disks snapshot').",
			},
			Explanation: "Snapshots são incrementais e globais/multi-regionais. Tanto 'gcloud compute snapshots create' quanto 'gcloud compute disks snapshot' são aceitos pelo GCP.",
			Canonical:   "gcloud compute snapshots create web-disk-snap --source-disk=web-01 --source-disk-zone=us-central1-a",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("snapshots"), Pos("create"), Pos("web-disk-snap")},
					Flags: []FlagRule{
						{Names: []string{"--source-disk"}, Required: true, Values: []string{"web-01"}},
						{Names: []string{"--source-disk-zone"}, Required: true, Values: []string{"us-central1-a"}},
					},
				},
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("disks"), Pos("snapshot"), Pos("web-01")},
					Flags: []FlagRule{
						{Names: []string{"--snapshot-names"}, Required: true, Values: []string{"web-disk-snap"}},
						{Names: []string{"--zone"}, Required: true, Values: []string{"us-central1-a"}},
					},
				},
			},
		},

		// ==================== GKE & KUBERNETES ====================
		{
			ID:         "gke-01",
			Domain:     DomainGKE,
			Difficulty: "Intermediário",
			Title:      "Criar cluster GKE Standard",
			Prompt:     "Crie um cluster GKE zonal chamado 'prod-cluster' na zona 'us-central1-a' com 3 nós do tipo 'e2-medium'.",
			Hints: []string{
				"Use 'gcloud container clusters create <NOME>'.",
				"Flags necessárias: '--zone', '--num-nodes' e '--machine-type'.",
			},
			Explanation: "Clusters GKE usam o grupo 'gcloud container clusters'. Passar '--zone' cria um cluster zonal; '--region' cria um cluster regional (mais resiliente).",
			Canonical:   "gcloud container clusters create prod-cluster --zone=us-central1-a --num-nodes=3 --machine-type=e2-medium",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("container"), Pos("clusters"), Pos("create"), Pos("prod-cluster")},
					Flags: []FlagRule{
						{Names: []string{"--zone"}, Required: true, Values: []string{"us-central1-a"}},
						{Names: []string{"--num-nodes"}, Required: true, Values: []string{"3"}},
						{Names: []string{"--machine-type"}, Required: true, Values: []string{"e2-medium"}},
					},
				},
			},
		},
		{
			ID:         "gke-02",
			Domain:     DomainGKE,
			Difficulty: "Básico",
			Title:      "Configurar kubeconfig para um cluster GKE",
			Prompt:     "Baixe as credenciais e configure o kubectl para acessar o cluster GKE 'prod-cluster' na zona 'us-central1-a'.",
			Hints: []string{
				"Use 'gcloud container clusters get-credentials <NOME>'.",
				"Não esqueça de especificar '--zone=us-central1-a'.",
			},
			Explanation: "Um dos comandos mais cobrados na ACE! 'get-credentials' atualiza o ~/.kube/config e define o contexto atual do kubectl.",
			Canonical:   "gcloud container clusters get-credentials prod-cluster --zone=us-central1-a",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("container"), Pos("clusters"), Pos("get-credentials"), Pos("prod-cluster")},
					Flags: []FlagRule{
						{Names: []string{"--zone"}, Required: true, Values: []string{"us-central1-a"}},
					},
				},
			},
		},
		{
			ID:         "gke-03",
			Domain:     DomainGKE,
			Difficulty: "Básico",
			Title:      "Criar Deployment no Kubernetes",
			Prompt:     "Crie um Deployment chamado 'api-web' usando a imagem 'gcr.io/prod-app/api:v1'.",
			Hints: []string{
				"Use 'kubectl create deployment <NOME>'.",
				"Informe a imagem com '--image=gcr.io/prod-app/api:v1'.",
			},
			Explanation: "'kubectl create deployment' cria rapidamente um Deployment imperativamente (também aceita abreviações como 'deploy').",
			Canonical:   "kubectl create deployment api-web --image=gcr.io/prod-app/api:v1",
			Accepted: []CommandSpec{
				{
					Binary:      "kubectl",
					Positionals: []PositionalRule{Pos("create"), Pos("deployment", "deploy"), Pos("api-web")},
					Flags: []FlagRule{
						{Names: []string{"--image"}, Required: true, Values: []string{"gcr.io/prod-app/api:v1"}},
					},
				},
			},
		},
		{
			ID:         "gke-04",
			Domain:     DomainGKE,
			Difficulty: "Intermediário",
			Title:      "Expor Deployment com LoadBalancer",
			Prompt:     "Exponha o deployment 'api-web' externamente usando um Service do tipo 'LoadBalancer', escutando na porta 80 e redirecionando para a porta 8080 do container.",
			Hints: []string{
				"Use 'kubectl expose deployment api-web'.",
				"Flags: '--type=LoadBalancer', '--port=80' e '--target-port=8080'.",
			},
			Explanation: "'--port' é a porta exposta pelo Service/LoadBalancer; '--target-port' é a porta onde a aplicação realmente escuta dentro do Pod.",
			Canonical:   "kubectl expose deployment api-web --type=LoadBalancer --port=80 --target-port=8080",
			Accepted: []CommandSpec{
				{
					Binary:      "kubectl",
					Positionals: []PositionalRule{Pos("expose"), Pos("deployment", "deploy"), Pos("api-web")},
					Flags: []FlagRule{
						{Names: []string{"--type"}, Required: true, Values: []string{"LoadBalancer"}},
						{Names: []string{"--port"}, Required: true, Values: []string{"80"}},
						{Names: []string{"--target-port"}, Required: true, Values: []string{"8080"}},
					},
				},
				{
					Binary:      "kubectl",
					Positionals: []PositionalRule{Pos("expose"), Pos("deployment/api-web", "deploy/api-web")},
					Flags: []FlagRule{
						{Names: []string{"--type"}, Required: true, Values: []string{"LoadBalancer"}},
						{Names: []string{"--port"}, Required: true, Values: []string{"80"}},
						{Names: []string{"--target-port"}, Required: true, Values: []string{"8080"}},
					},
				},
			},
		},
		{
			ID:         "gke-05",
			Domain:     DomainGKE,
			Difficulty: "Básico",
			Title:      "Escalar réplicas de um Deployment",
			Prompt:     "Escale o deployment 'api-web' para 5 réplicas usando kubectl.",
			Hints: []string{
				"Use 'kubectl scale deployment api-web'.",
				"Passe a quantidade com '--replicas=5'.",
			},
			Explanation: "'kubectl scale' ajusta imediatamente o número desejado de Pods gerenciados por um Deployment ou ReplicaSet.",
			Canonical:   "kubectl scale deployment api-web --replicas=5",
			Accepted: []CommandSpec{
				{
					Binary:      "kubectl",
					Positionals: []PositionalRule{Pos("scale"), Pos("deployment", "deploy"), Pos("api-web")},
					Flags: []FlagRule{
						{Names: []string{"--replicas"}, Required: true, Values: []string{"5"}},
					},
				},
				{
					Binary:      "kubectl",
					Positionals: []PositionalRule{Pos("scale"), Pos("deployment/api-web", "deploy/api-web")},
					Flags: []FlagRule{
						{Names: []string{"--replicas"}, Required: true, Values: []string{"5"}},
					},
				},
			},
		},
		{
			ID:         "gke-06",
			Domain:     DomainGKE,
			Difficulty: "Intermediário",
			Title:      "Fazer rollback de um Deployment",
			Prompt:     "O último deploy de 'api-web' apresentou erro em produção. Reverta imediatamente o deployment para a revisão anterior.",
			Hints: []string{
				"Use o subcomando 'kubectl rollout'.",
				"A ação para reverter é 'undo' seguida do recurso 'deployment/api-web' (ou 'deployment api-web').",
			},
			Explanation: "'kubectl rollout undo deployment/api-web' retorna o Deployment para o ReplicaSet da revisão anterior sem precisar editar o manifesto.",
			Canonical:   "kubectl rollout undo deployment/api-web",
			Accepted: []CommandSpec{
				{
					Binary:      "kubectl",
					Positionals: []PositionalRule{Pos("rollout"), Pos("undo"), Pos("deployment/api-web", "deploy/api-web")},
				},
				{
					Binary:      "kubectl",
					Positionals: []PositionalRule{Pos("rollout"), Pos("undo"), Pos("deployment", "deploy"), Pos("api-web")},
				},
			},
		},

		// ==================== NETWORKING & VPC ====================
		{
			ID:         "vpc-01",
			Domain:     DomainVPC,
			Difficulty: "Básico",
			Title:      "Criar VPC em modo Custom",
			Prompt:     "Crie uma rede VPC chamada 'custom-vpc' no modo custom (sem criação automática de subnets).",
			Hints: []string{
				"Use 'gcloud compute networks create <NOME>'.",
				"Adicione '--subnet-mode=custom'.",
			},
			Explanation: "Em produção e na ACE, redes 'custom' são recomendadas pois evitam sobreposição de IPs (CIDRs) e dão controle total sobre as subnets criadas por região.",
			Canonical:   "gcloud compute networks create custom-vpc --subnet-mode=custom",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("networks"), Pos("create"), Pos("custom-vpc")},
					Flags: []FlagRule{
						{Names: []string{"--subnet-mode"}, Required: true, Values: []string{"custom"}},
					},
				},
			},
		},
		{
			ID:         "vpc-02",
			Domain:     DomainVPC,
			Difficulty: "Intermediário",
			Title:      "Criar Subnet em uma VPC",
			Prompt:     "Crie uma subnet chamada 'app-subnet' dentro da rede 'custom-vpc', na região 'us-central1', com o bloco CIDR '10.10.0.0/24'.",
			Hints: []string{
				"Use 'gcloud compute networks subnets create <NOME>'.",
				"Flags: '--network', '--region' e '--range'.",
			},
			Explanation: "No GCP, VPCs são recursos globais, mas Subnets são sempre **regionais** (abrangendo todas as zonas daquela região).",
			Canonical:   "gcloud compute networks subnets create app-subnet --network=custom-vpc --region=us-central1 --range=10.10.0.0/24",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("networks"), Pos("subnets"), Pos("create"), Pos("app-subnet")},
					Flags: []FlagRule{
						{Names: []string{"--network"}, Required: true, Values: []string{"custom-vpc"}},
						{Names: []string{"--region"}, Required: true, Values: []string{"us-central1"}},
						{Names: []string{"--range"}, Required: true, Values: []string{"10.10.0.0/24"}},
					},
				},
			},
		},
		{
			ID:         "vpc-03",
			Domain:     DomainVPC,
			Difficulty: "Intermediário",
			Title:      "Criar regra de Firewall para HTTP/HTTPS",
			Prompt:     "Crie uma regra de firewall 'allow-web' na rede 'custom-vpc' permitindo 'tcp:80' e 'tcp:443' de qualquer origem ('0.0.0.0/0') para instâncias com a tag 'web-server'.",
			Hints: []string{
				"Use 'gcloud compute firewall-rules create allow-web'.",
				"Flags: '--network', '--allow=tcp:80,tcp:443', '--source-ranges=0.0.0.0/0' e '--target-tags=web-server'.",
			},
			Explanation: "Regras de firewall do GCP são stateful e aplicadas no nível da VPC. Por padrão a direção é INGRESS e a ação é ALLOW quando se usa '--allow'.",
			Canonical:   "gcloud compute firewall-rules create allow-web --network=custom-vpc --allow=tcp:80,tcp:443 --source-ranges=0.0.0.0/0 --target-tags=web-server",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("firewall-rules"), Pos("create"), Pos("allow-web")},
					Flags: []FlagRule{
						{Names: []string{"--network"}, Required: true, Values: []string{"custom-vpc"}},
						{Names: []string{"--allow"}, Required: true, Values: []string{"tcp:80,tcp:443"}, CommaSet: true},
						{Names: []string{"--source-ranges"}, Required: true, Values: []string{"0.0.0.0/0"}},
						{Names: []string{"--target-tags"}, Required: true, Values: []string{"web-server"}},
						{Names: []string{"--direction"}, Required: false, Values: []string{"INGRESS"}, CaseInsensitive: true},
					},
				},
			},
		},
		{
			ID:         "vpc-04",
			Domain:     DomainVPC,
			Difficulty: "Básico",
			Title:      "Reservar IP externo estático regional",
			Prompt:     "Reserve um endereço IP externo estático chamado 'web-static-ip' na região 'us-central1'.",
			Hints: []string{
				"Use 'gcloud compute addresses create <NOME>'.",
				"Passe '--region=us-central1' (sem ela ou com '--global', cria-se IP global para LB).",
			},
			Explanation: "IPs estáticos ligados a VMs ou Network Load Balancers são **regionais** ('--region'); IPs para HTTP(S) Load Balancers globais usam '--global'.",
			Canonical:   "gcloud compute addresses create web-static-ip --region=us-central1",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("compute"), Pos("addresses"), Pos("create"), Pos("web-static-ip")},
					Flags: []FlagRule{
						{Names: []string{"--region"}, Required: true, Values: []string{"us-central1"}},
					},
				},
			},
		},

		// ==================== CLOUD STORAGE ====================
		{
			ID:         "gcs-01",
			Domain:     DomainStorage,
			Difficulty: "Básico",
			Title:      "Criar bucket Nearline",
			Prompt:     "Crie o bucket 'gs://empresa-backups-prod' na localização 'us-central1' com classe de armazenamento padrão 'NEARLINE'.",
			Hints: []string{
				"Aceita tanto o moderno 'gcloud storage buckets create' quanto o clássico 'gsutil mb'.",
				"No gcloud storage: '--location=us-central1 --default-storage-class=NEARLINE'. No gsutil: '-l us-central1 -c NEARLINE'.",
			},
			Explanation: "O Google vem migrando exemplos de 'gsutil' para 'gcloud storage', mas ambos podem aparecer nos estudos da ACE. Nearline é ideal para dados acessados < 1 vez por mês.",
			Canonical:   "gcloud storage buckets create gs://empresa-backups-prod --location=us-central1 --default-storage-class=NEARLINE",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("storage"), Pos("buckets"), Pos("create"), Pos("gs://empresa-backups-prod")},
					Flags: []FlagRule{
						{Names: []string{"--location"}, Required: true, Values: []string{"us-central1"}, CaseInsensitive: true},
						{Names: []string{"--default-storage-class"}, Required: true, Values: []string{"NEARLINE"}, CaseInsensitive: true},
					},
				},
				{
					Binary:      "gsutil",
					Positionals: []PositionalRule{Pos("mb"), Pos("gs://empresa-backups-prod")},
					Flags: []FlagRule{
						{Names: []string{"-l"}, Required: true, Values: []string{"us-central1"}, CaseInsensitive: true},
						{Names: []string{"-c"}, Required: true, Values: []string{"NEARLINE"}, CaseInsensitive: true},
					},
				},
			},
		},
		{
			ID:         "gcs-02",
			Domain:     DomainStorage,
			Difficulty: "Básico",
			Title:      "Copiar diretório recursivamente para bucket",
			Prompt:     "Copie recursivamente o diretório local './site' para o bucket 'gs://empresa-site-prod'.",
			Hints: []string{
				"Use 'gcloud storage cp' (ou 'gsutil cp').",
				"Adicione a flag recursiva '-r' (ou '--recursive' no gcloud storage).",
			},
			Explanation: "'gcloud storage cp -r' já executa transferências em paralelo por padrão (no gsutil, costumava-se adicionar '-m' antes do 'cp' para paralelismo).",
			Canonical:   "gcloud storage cp -r ./site gs://empresa-site-prod",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("storage"), Pos("cp"), Pos("./site", "site"), Pos("gs://empresa-site-prod", "gs://empresa-site-prod/")},
					Flags: []FlagRule{
						{Names: []string{"-r", "--recursive", "-R"}, Required: true, Boolean: true},
					},
				},
				{
					Binary:      "gsutil",
					Positionals: []PositionalRule{Pos("cp"), Pos("./site", "site"), Pos("gs://empresa-site-prod", "gs://empresa-site-prod/")},
					Flags: []FlagRule{
						{Names: []string{"-r", "-R"}, Required: true, Boolean: true},
						{Names: []string{"-m"}, Required: false, Boolean: true},
					},
				},
			},
		},
		{
			ID:         "gcs-03",
			Domain:     DomainStorage,
			Difficulty: "Intermediário",
			Title:      "Sincronizar diretório local com bucket",
			Prompt:     "Sincronize recursivamente a pasta local './assets' com o bucket 'gs://empresa-assets-prod' copiando apenas o que mudou.",
			Hints: []string{
				"Use 'gcloud storage rsync' ou 'gsutil rsync'.",
				"Passe a flag '-r' (ou '--recursive') entre origem e destino.",
			},
			Explanation: "'rsync' compara checksums/tamanhos e transfere apenas diferenças. Adicione '--delete-unmatched-destination-objects' (ou '-d' no gsutil) quando quiser espelho exato.",
			Canonical:   "gcloud storage rsync -r ./assets gs://empresa-assets-prod",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("storage"), Pos("rsync"), Pos("./assets", "assets"), Pos("gs://empresa-assets-prod", "gs://empresa-assets-prod/")},
					Flags: []FlagRule{
						{Names: []string{"-r", "--recursive", "-R"}, Required: true, Boolean: true},
					},
				},
				{
					Binary:      "gsutil",
					Positionals: []PositionalRule{Pos("rsync"), Pos("./assets", "assets"), Pos("gs://empresa-assets-prod", "gs://empresa-assets-prod/")},
					Flags: []FlagRule{
						{Names: []string{"-r", "-R"}, Required: true, Boolean: true},
						{Names: []string{"-m"}, Required: false, Boolean: true},
					},
				},
			},
		},
		{
			ID:         "gcs-04",
			Domain:     DomainStorage,
			Difficulty: "Intermediário",
			Title:      "Ativar Object Versioning em um bucket",
			Prompt:     "Habilite o versionamento de objetos (Object Versioning) no bucket 'gs://empresa-backups-prod'.",
			Hints: []string{
				"No gcloud storage: 'gcloud storage buckets update gs://... --versioning'.",
				"No gsutil: 'gsutil versioning set on gs://...'.",
			},
			Explanation: "Object Versioning protege contra sobrescrita e exclusão acidental mantendo versões noncurrent — sempre combine com uma regra de Lifecycle para evitar custos crescentes.",
			Canonical:   "gcloud storage buckets update gs://empresa-backups-prod --versioning",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("storage"), Pos("buckets"), Pos("update"), Pos("gs://empresa-backups-prod")},
					Flags: []FlagRule{
						{Names: []string{"--versioning"}, Required: true, Boolean: true},
					},
				},
				{
					Binary:      "gsutil",
					Positionals: []PositionalRule{Pos("versioning"), Pos("set"), Pos("on"), Pos("gs://empresa-backups-prod")},
				},
			},
		},
		{
			ID:         "gcs-05",
			Domain:     DomainStorage,
			Difficulty: "Intermediário",
			Title:      "Aplicar política de Lifecycle em um bucket",
			Prompt:     "Aplique o arquivo de política de ciclo de vida 'lifecycle.json' no bucket 'gs://empresa-backups-prod'.",
			Hints: []string{
				"No gcloud storage: 'gcloud storage buckets update <BUCKET> --lifecycle-file=lifecycle.json'.",
				"No gsutil: 'gsutil lifecycle set lifecycle.json <BUCKET>'.",
			},
			Explanation: "Regras de Lifecycle automatizam transição de storage class (ex: Standard -> Coldline após 90 dias) ou exclusão de objetos antigos.",
			Canonical:   "gcloud storage buckets update gs://empresa-backups-prod --lifecycle-file=lifecycle.json",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("storage"), Pos("buckets"), Pos("update"), Pos("gs://empresa-backups-prod")},
					Flags: []FlagRule{
						{Names: []string{"--lifecycle-file"}, Required: true, Values: []string{"lifecycle.json", "./lifecycle.json"}},
					},
				},
				{
					Binary:      "gsutil",
					Positionals: []PositionalRule{Pos("lifecycle"), Pos("set"), Pos("lifecycle.json", "./lifecycle.json"), Pos("gs://empresa-backups-prod")},
				},
			},
		},

		// ==================== BIGQUERY ====================
		{
			ID:         "bq-01",
			Domain:     DomainBigQuery,
			Difficulty: "Básico",
			Title:      "Criar dataset no BigQuery",
			Prompt:     "Crie um dataset chamado 'vendas_prod' na localização 'US' usando a CLI do BigQuery.",
			Hints: []string{
				"Use o comando 'bq mk'.",
				"Adicione '--dataset' (ou '-d') e '--location=US'.",
			},
			Explanation: "'bq mk --dataset --location=US <DATASET>' cria o dataset na região escolhida. A localização do dataset não pode ser alterada depois de criada!",
			Canonical:   "bq mk --dataset --location=US vendas_prod",
			Accepted: []CommandSpec{
				{
					Binary:      "bq",
					Positionals: []PositionalRule{Pos("mk"), Pos("vendas_prod")},
					Flags: []FlagRule{
						{Names: []string{"--dataset", "-d"}, Required: false, Boolean: true},
						{Names: []string{"--location"}, Required: true, Values: []string{"US"}, CaseInsensitive: true},
					},
				},
			},
		},
		{
			ID:         "bq-02",
			Domain:     DomainBigQuery,
			Difficulty: "Intermediário",
			Title:      "Carregar CSV do Cloud Storage no BigQuery",
			Prompt:     "Carregue o arquivo 'gs://empresa-dados/pedidos.csv' na tabela 'vendas_prod.pedidos' usando formato CSV com detecção automática de schema.",
			Hints: []string{
				"Use 'bq load <TABELA> <ORIGEM_GCS>'.",
				"Flags: '--source_format=CSV' e '--autodetect'.",
			},
			Explanation: "Atenção ao formato do nome da tabela no bq: 'dataset.tabela' (ou 'projeto:dataset.tabela'). A flag '--source_format' usa underscore no bq CLI.",
			Canonical:   "bq load --source_format=CSV --autodetect vendas_prod.pedidos gs://empresa-dados/pedidos.csv",
			Accepted: []CommandSpec{
				{
					Binary:      "bq",
					Positionals: []PositionalRule{Pos("load"), Pos("vendas_prod.pedidos"), Pos("gs://empresa-dados/pedidos.csv")},
					Flags: []FlagRule{
						{Names: []string{"--source_format", "--source-format"}, Required: true, Values: []string{"CSV"}, CaseInsensitive: true},
						{Names: []string{"--autodetect"}, Required: true, Boolean: true},
					},
				},
			},
		},
		{
			ID:         "bq-03",
			Domain:     DomainBigQuery,
			Difficulty: "Básico",
			Title:      "Executar query em Standard SQL",
			Prompt:     "Execute a query 'SELECT COUNT(*) FROM vendas_prod.pedidos' via CLI garantindo o uso de Standard SQL (desativando Legacy SQL).",
			Hints: []string{
				"Use 'bq query' com a flag '--use_legacy_sql=false'.",
				"Coloque a instrução SQL entre aspas simples ou duplas.",
			},
			Explanation: "No 'bq query', o padrão histórico era Legacy SQL; na prova da ACE, '--use_legacy_sql=false' (ou '--nouse_legacy_sql') é o padrão esperado para Standard SQL.",
			Canonical:   `bq query --use_legacy_sql=false "SELECT COUNT(*) FROM vendas_prod.pedidos"`,
			Accepted: []CommandSpec{
				{
					Binary:      "bq",
					Positionals: []PositionalRule{Pos("query"), PosCI("SELECT COUNT(*) FROM vendas_prod.pedidos")},
					Flags: []FlagRule{
						{Names: []string{"--use_legacy_sql"}, Required: true, Values: []string{"false"}, CaseInsensitive: true},
					},
				},
				{
					Binary:      "bq",
					Positionals: []PositionalRule{Pos("query"), PosCI("SELECT COUNT(*) FROM vendas_prod.pedidos")},
					Flags: []FlagRule{
						{Names: []string{"--nouse_legacy_sql"}, Required: true, Boolean: true},
					},
				},
			},
		},
		{
			ID:         "bq-04",
			Domain:     DomainBigQuery,
			Difficulty: "Intermediário",
			Title:      "Exportar tabela do BigQuery para Cloud Storage",
			Prompt:     "Exporte a tabela 'vendas_prod.pedidos' em formato CSV para 'gs://empresa-export/pedidos.csv'.",
			Hints: []string{
				"Use 'bq extract <TABELA> <DESTINO_GCS>'.",
				"Informe '--destination_format=CSV'.",
			},
			Explanation: "O BigQuery exporta dados diretamente para o Cloud Storage via 'bq extract' (custo de exportação é gratuito, paga-se apenas o armazenamento no GCS).",
			Canonical:   "bq extract --destination_format=CSV vendas_prod.pedidos gs://empresa-export/pedidos.csv",
			Accepted: []CommandSpec{
				{
					Binary:      "bq",
					Positionals: []PositionalRule{Pos("extract"), Pos("vendas_prod.pedidos"), Pos("gs://empresa-export/pedidos.csv")},
					Flags: []FlagRule{
						{Names: []string{"--destination_format", "--destination-format"}, Required: true, Values: []string{"CSV"}, CaseInsensitive: true},
					},
				},
			},
		},

		// ==================== CLOUD RUN & SERVERLESS ====================
		{
			ID:         "run-01",
			Domain:     DomainCloudRun,
			Difficulty: "Básico",
			Title:      "Deploy de serviço público no Cloud Run",
			Prompt:     "Faça deploy do serviço 'checkout-api' no Cloud Run na região 'us-central1' usando a imagem 'gcr.io/prod-app/checkout:v2' e permitindo acesso público sem autenticação.",
			Hints: []string{
				"Use 'gcloud run deploy <SERVICO>'.",
				"Flags: '--image', '--region' e '--allow-unauthenticated'.",
			},
			Explanation: "Por segurança, serviços Cloud Run negam chamadas não autenticadas por padrão; '--allow-unauthenticated' concede roles/run.invoker a 'allUsers'.",
			Canonical:   "gcloud run deploy checkout-api --image=gcr.io/prod-app/checkout:v2 --region=us-central1 --allow-unauthenticated",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("run"), Pos("deploy"), Pos("checkout-api")},
					Flags: []FlagRule{
						{Names: []string{"--image"}, Required: true, Values: []string{"gcr.io/prod-app/checkout:v2"}},
						{Names: []string{"--region"}, Required: true, Values: []string{"us-central1"}},
						{Names: []string{"--allow-unauthenticated"}, Required: true, Boolean: true},
					},
				},
			},
		},
		{
			ID:         "run-02",
			Domain:     DomainCloudRun,
			Difficulty: "Avançado",
			Title:      "Dividir tráfego (Canary) no Cloud Run",
			Prompt:     "Divida o tráfego do serviço Cloud Run 'checkout-api' (região 'us-central1') enviando 80% para 'checkout-api-v1' e 20% para 'checkout-api-v2'.",
			Hints: []string{
				"Use 'gcloud run services update-traffic checkout-api'.",
				"Passe '--region=us-central1' e '--to-revisions=checkout-api-v1=80,checkout-api-v2=20'.",
			},
			Explanation: "Traffic splitting nativo no Cloud Run permite canary releases e rollback instantâneo apenas redirecionando porcentagens entre revisões.",
			Canonical:   "gcloud run services update-traffic checkout-api --region=us-central1 --to-revisions=checkout-api-v1=80,checkout-api-v2=20",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("run"), Pos("services"), Pos("update-traffic"), Pos("checkout-api")},
					Flags: []FlagRule{
						{Names: []string{"--region"}, Required: true, Values: []string{"us-central1"}},
						{Names: []string{"--to-revisions"}, Required: true, Values: []string{"checkout-api-v1=80,checkout-api-v2=20"}, CommaSet: true},
					},
				},
			},
		},
		{
			ID:         "run-03",
			Domain:     DomainCloudRun,
			Difficulty: "Intermediário",
			Title:      "Deploy de Cloud Function Gen2 com gatilho HTTP",
			Prompt:     "Faça deploy de uma Cloud Function 2nd gen chamada 'process-order' usando runtime 'python312', região 'us-central1' e gatilho HTTP.",
			Hints: []string{
				"Use 'gcloud functions deploy process-order'.",
				"Flags: '--gen2', '--runtime=python312', '--region=us-central1' e '--trigger-http'.",
			},
			Explanation: "Cloud Functions 2nd gen rodam sobre Cloud Run e Eventarc. A flag '--gen2' seleciona a 2ª geração e '--trigger-http' expõe um endpoint HTTPS.",
			Canonical:   "gcloud functions deploy process-order --gen2 --runtime=python312 --region=us-central1 --trigger-http",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("functions"), Pos("deploy"), Pos("process-order")},
					Flags: []FlagRule{
						{Names: []string{"--gen2"}, Required: true, Boolean: true},
						{Names: []string{"--runtime"}, Required: true, Values: []string{"python312"}},
						{Names: []string{"--region"}, Required: true, Values: []string{"us-central1"}},
						{Names: []string{"--trigger-http"}, Required: true, Boolean: true},
					},
				},
			},
		},
		{
			ID:         "run-04",
			Domain:     DomainCloudRun,
			Difficulty: "Básico",
			Title:      "Deploy no App Engine sem migrar tráfego",
			Prompt:     "Faça deploy de uma nova versão da aplicação no App Engine sem direcionar tráfego para ela imediatamente.",
			Hints: []string{
				"Use 'gcloud app deploy'.",
				"Adicione a flag booleana '--no-promote'.",
			},
			Explanation: "'gcloud app deploy --no-promote' sobe a nova versão em paralelo permitindo testar pela URL da versão antes de migrar ou dividir tráfego com 'gcloud app services set-traffic'.",
			Canonical:   "gcloud app deploy --no-promote",
			Accepted: []CommandSpec{
				{
					Binary:      "gcloud",
					Positionals: []PositionalRule{Pos("app"), Pos("deploy")},
					Flags: []FlagRule{
						{Names: []string{"--no-promote"}, Required: true, Boolean: true},
					},
				},
			},
		},
	}
}

// ByDomain filters challenges belonging to a specific domain.
func ByDomain(domain Domain) []Challenge {
	var out []Challenge
	for _, c := range All() {
		if c.Domain == domain {
			out = append(out, c)
		}
	}
	return out
}

// FindByID finds a challenge by its unique ID.
func FindByID(id string) (Challenge, bool) {
	for _, c := range All() {
		if c.ID == id {
			return c, true
		}
	}
	return Challenge{}, false
}
