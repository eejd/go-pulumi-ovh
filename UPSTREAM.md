# UPSTREAM.md

Record of work carried on `local` that is not in the upstream release it is based on
(`ovh/pulumi-ovh`). Policy: `/opt/hive-ecosystem/docs/conventions/HIVE_CODING_AGENT_BASELINE.md`
§ Soft forks. `main` mirrors upstream; `topic/*` branches are cut from release tags and are the
only source of upstream PRs; `local` merges them; tags `v<base>-local<NN>` are cut on `local`.

| Change | Source | Upstream status |
|---|---|---|
| ovh_vps ComputeID uses serviceName (refresh no longer drops an imported VPS) | `eejd/go-pulumi-ovh` `topic/vps-compute-id` @ eb04a5d5 (own work; fixes ovh/pulumi-ovh#306 and the refresh symptom of #414) | Not proposed upstream yet; soaking in the Hive IaC spike |
