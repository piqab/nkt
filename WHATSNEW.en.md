# What's new in NetKnownsThat

Short notes per version in English — what the user sees, not the list of
commits (that is [CHANGELOG.md](CHANGELOG.md)). The Russian original is
[WHATSNEW.md](WHATSNEW.md); both files get a section with every bump of
`VERSION`, headed `## vX.Y.Z` exactly like the release tag. On a release
`.github/workflows/release.yml` appends the English sections to the
release body after a `<!-- en -->` marker, and the hub shows the reader
their language in "About" when a newer version appears. Newest first.

## v1.27.2 — 2026-12-12

- **Security alert triage.** CodeQL: script token bounds checks made sequential (every index provably in bounds before use), host names in the rename-cascade journal sanitized of control characters (log-injection). Dependabot: react-router-dom 7.18.4 → 7.18.7 (react-router ≥ 7.18.5 — prototype pollution and SSR DoS advisories closed). Removed an orphaned dist asset left by a squash merge.

## v1.27.1 — 2026-12-12

- **Docs for `set … generate:…` completed.** The Scripts guide ru+en and the feature lists (FEATURES and the site features page) describe the new form and the one-time reveal of created secrets; the command reference and the built-in help were updated in 1.27.0.

## v1.27.0 — 2026-12-12

- **Scripts can create secrets themselves: `set NAME generate:KIND`.** The kinds mirror the pipeline env (hex12/hex16/hex32/base64-32/base64-48/password): the hub generates the value at run time, does not ask for it, never writes it to the journal or the script text, and shows it once in a “Generated secrets” window above the job log (with copy buttons); a resumed job gets the same value. Quoted “generate:…” and multi-word values stay literals as before, unknown kinds refuse with a hint; old scripts are unaffected. The “Script commands” page and the built-in help are updated.

## v1.26.3 — 2026-12-12

- **Security update of the toolchain and dependencies.** Go 1.26.11 → 1.26.12 (net/http, httputil, mime/multipart fixes: GO-2026-7052/7051/7049/7039/7037), golang.org/x/net v0.62.0 → v0.64.0, github.com/pkg/sftp v1.13.11 → v1.13.13 (GO-2026-7077). govulncheck reports “No vulnerabilities found”; CI takes Go from go.mod, so releases are now built with the fixed toolchain. Already published releases built with go1.26.11 stay vulnerable until rebuilt — install 1.26.3.

## v1.26.2 — 2026-12-12

- **The static script check no longer reports a false “host/group already exists” for parameter names.** “Check” runs without parameter values and substitutes the placeholder “1” for names; the existence check counted it as an existing host/group, so any `host ${NAME}` / `group ${NAME}` failed on an empty hub. The placeholder no longer counts as existing; references like `on ${NAME}` still pass, and real duplicates — in the hub, in repeated declarations and with values filled in at run time — are still caught.

## v1.26.1 — 2026-12-05

- **Release descriptions no longer hit GitHub's limit.** The release body accumulates since the last stable tag and on a long history outgrew the API's 125000-character limit — creating the release failed with 422. The release step now drops the oldest notes sections (in both language blocks) until the body fits a 120000-character budget and appends a link to the full WHATSNEW at that tag; the newest sections and the language marker survive, so the hub keeps showing the reader their language.

## v1.26.0 — 2026-12-05

- **The hosts map, Kubernetes clusters, the assistant and MCP are stable features now.** Available without any toggles in "About": the "Map" switch and the "Clusters" card are always visible, the "Clusters" menu item is there, the assistant is available to admins, and MCP answers by the API token's rights. The "Experimental features" card stays hidden while there is nothing experimental — the mechanism (hub-wide setting, diff/history window, export) is kept for future features. The "Experimental feature" labels are gone from the Scripts, Deployments and Clusters pages and guides; the warnings keep their essence as "no rollback — Check/Dry run first" notes. The admin-token agent warning moved to the MCP guide and the "MCP examples" block of the token settings.

## v1.25.7 — 2026-11-24

- **Renaming a host no longer cuts off its plugins.** The hub retargets the settings of every plugin installed on the renamed host (Technitium DNS or any other) to the new name — previously each plugin call failed with `plugin.hostGone` after a rename until the setting was fixed by hand. The journal shows a `plugin.host_renamed` entry listing the moved plugins. DNS autonames converge on their own: at the next check (every 10 minutes) or immediately via “Check” in the Plugins section; names inside scripts and pipelines are not rewritten. The hub-plugins guide ru+en gained a paragraph in “Where to put plugins”.

## v1.25.6 — 2026-11-18

- **The forward link from the cluster area no longer confuses interface scopes.** The cluster “Kubernetes” scope is checked before the host scope: a live `hostScope` left over from a previously opened host sent the link to `/f/local/<token>/` — the forward manager of the hub machine, which has no session (“forward not found or closed”), while the session lived on the control plane agent. Now the link from the cluster window is always `/f/{cp host id}/{token}/` (and when the control plane id is not yet known — the previous `/api` path in the sandbox); from a host's Kubernetes — as before.

## v1.25.5 — 2026-11-18

- **Port forwards from the cluster area open on the forward address by the control plane's host id.** The link from the cluster's “Kubernetes” goes to `/f/{cp host id}/{token}/` on the hub's separate forward address, and the hub proxies it to the control plane agent where the forward session and kubectl live (without the host id — the previous `/api` path in the sandbox); the app behind the hub route gets the browser's address in Host through `X-NKT-Forward-Host`. Without the host id in the link the handler answered “forward not found or closed” — the session is created on the agent, not on the hub.

## v1.25.4 — 2026-11-18

- **Kubernetes port forwards: the app sees the external address in Host, and the window honestly warns about the sandbox.** On the separate forward address (`NKT_FORWARD_ADDR`) the proxy puts the configured address into the app's Host header instead of the synthetic 127.0.0.1:port — the app's “default port” logic (redirects, canonical URLs) matches the page address; the value comes from the server configuration only, and the sandbox on the `/api` path is untouched. Without the address configured the forward window says outright: applications reading localStorage/sessionStorage at startup do not work in the sandbox (SecurityError) — configuring `NKT_FORWARD_ADDR` is the cure. The hub-clusters guide ru+en gained the “Port forwarding: two modes” bullet.

## v1.25.3 — 2026-11-15

- **A long script line no longer breaks the interface, and jobs got a number and a click-to-open log.** The script generated from a saved preset splits a placement that does not fit one line into per-host `set` variables, and the `k8s create` line references the join through `nodes "${NODES}"`; every command carries a comment saying what it does. In the “Jobs” list the first column is the job number, the log opens by clicking the name, and a long step line is clipped with an ellipsis (the whole text in a hint), so the “log” and “cancel” icons stay on screen; the job log header shows the job's number and its start/finish times. The “Background operations” plate clips the step line to two lines. The “Start from a ready one” list of the script editor scrolls within the window, and the editor window no longer stretches past the screen because of a long text.

## v1.25.2 — 2026-11-15

- **A ready-made “A service from the cluster to the outside through Traffic Fly” script.** In “Ready-made scripts ▾” of the editor and on the “Script commands” page — an example for an existing cluster: Cilium Ingress on port 8080 of the nodes, a service with its Ingress as one manifest, a `fly route https` to all cluster nodes with TLS at the gateway and an outside check with `wait url`; in the comments — a NodePort variant for raw TCP and handing the domain to a “by rights” token (`fly own`). At start the script asks for the cluster name and the service domain.

## v1.25.1 — 2026-11-15

- **A saved cluster preset opens as a ready-made script.** The **“Ready-made scripts ▾”** list of the script editor gained a **“Cluster presets”** group: a preset saved in the “New cluster” form is inserted as a whole `k8s create` script — with the placement string and its per-entry parameters, the load balancer and HAProxy parameters, the add-on list, the shared address and port expose, and the Cilium values block when one was saved. The script behaves like a hand-written one: “Check”, “Dry run”, saving with version history, running. The form itself now also stores the Cilium values in the preset — picking a preset returns them into the form along with the rest of the fields.

## v1.25.0 — 2026-11-15

- **The script `k8s create` caught up with the cluster form: per-entry parameters, a built-in load balancer, an add-on list.** In the placement string each machine entry can carry its own `cpu N`, `mem MB`, `disk GB`, `image IMAGE` and `network NETWORK` (a libvirt NAT network name); the `lb` entry is the built-in HAProxy load balancer machine, configured by the `haproxy connect=…,client=…,server=…,maxconn=…,stats=…,algo=source|roundrobin` argument (timeouts in ms, stats port, algorithm). `addons longhorn=1.12.1,ingress-nginx,cert-manager,…` is a list of registry add-ons (each with or without a version) superseding the single `addon`, which keeps working. The `prepare` flag warms the image and package caches in a dry run of the script, like the “with preparation” checkbox of the form. Whatever an entry doesn't name comes from the command's shared arguments — old scripts need no rewrite.

## v1.24.1 — 2026-11-15

- **Scripts build clusters with the internal path and Cilium values, and install Helm releases.** `on HOST k8s create` got the `internal` flag — the internal path to the shared address, like the checkbox of the “Clusters” form: the gateway comes from `gateway` (empty — the only one on the hub), and the hub derives the shared address itself (the gateway plan address, port 6443 or the one from `endpoint`). The command block up to `end` is the Helm values YAML for Cilium. The new command `k8s CLUSTER helm RELEASE chart CHART repo URL [version V] [namespace NS] [set K=V,…]` installs or upgrades any chart as a job on the cluster's first control plane: values — in the command block, single parameters — through `set` (each with its own `--set`, overriding the values); a dry run checks the cluster and the fields, and a “by rights” token is limited to its namespaces. Available wherever scripts run, MCP included (`run_script`).

## v1.24.0 — 2026-11-15

- **Cluster control planes are created with the web terminal enabled.** nkt on control plane machines is installed as if the “web terminal” checkbox were ticked in the host card: debugging kubeadm, kubectl and the cluster internals with a console from the hub works right away, without SSH. Workers and load balancers are still created with the terminal off. When the build finishes off a machine from a previous attempt, the flag is updated in the record and takes effect at the next agent install or update.
- **The “Helm to clusters” button is removed from the “Kubernetes clusters” section.** One YAML into many clusters on the same page is covered by the “Manifests” card — and covered better: with a revision history, a text diff and `kubectl diff` per cluster; a Helm release for a particular cluster is installed from its “Kubernetes” section, and deployment pipelines keep installing charts as before. The hub job and the `/hub/k8s/helm/install` endpoint are removed; helm on the nodes and addon installation (Cilium, Longhorn and the rest) are untouched.

## v1.23.6 — 2026-11-14

- **The probe in the token failure detail no longer makes a TLS exception.** The healthz probe of the shared address validates the endpoint certificate with the CA from the same admin.conf: kubeadm routinely puts the shared address into the API certificate's SANs, so the validation passes cleanly and the `InsecureSkipVerify` exception is gone (CodeQL/gosec G402 findings). If an address is ever not covered by the certificate, the x509 refusal lands in the failure detail and names the mismatch itself — previously the skip hid it. If admin.conf has no readable CA, the probe honestly says so instead of silently skipping the validation.

## v1.23.5 — 2026-11-14

- **A node's own connection to the shared address no longer hangs: the gateway closes it with a SNAT.** The kubelet of every control plane dials the cluster shared address, and the source hash could land the node on itself — after the DNAT the packet returned to the same node with its own address as the source, and the reply reached neither the client nor the gateway (the gateway's counter showed bare SYNs with no answers). The gateway's postrouting now carries SNAT rules to its plan address for “source == target” connections on the live targets of internal routes: the reply path closes through the gateway, and balancing and failover stay uniform for every node — when its own API dies, the kubelet rehashes onto the live targets.
- **The join token is taken through the shared address; the loopback workaround is gone.** The kubeadm commands for the token and the certificate key use the regular admin.conf again: kubeadm itself puts the `--control-plane-endpoint` into the API certificate's SANs, and as of this release the shared address works from the node itself (the SNAT above). The loopback copy of admin.conf (`/run/nkt-kubeadm-loop.conf`) is removed — the API certificate never covered it (no 127.0.0.1 in the SANs), and `kubeadm token create` hung to its deadline with an empty stderr. The healthz probe in the failure detail checks the actual server from admin.conf and prints its address.
- **Applying a map with an internal route is refused on an old gateway.** A gateway older than 1.23.1 silently ignores the `internal` flag and renders the route as external — nodes from the tunnel get an RST from the gateway itself while the summary looks green. Applying now fails with “gateway X version Y does not support internal routes (1.23.1 or newer required): update the gateway”.

## v1.23.4 — 2026-11-14

- **A join-token failure now names its reason instead of showing a blank.** The line “join token: ” with nothing after it meant the agent's kubeadm command had been killed at its deadline and its output never arrived (the `systemd-run` wrapper dies first) — there was nothing to diagnose. Now the error shows which command, whether it was interrupted at the deadline or exited on its own and with which code, the last line of stderr (or that it is empty), and whether the node's own API answers the loopback healthz at the moment of the failure — “ok” separates a live node from a dead API without visiting the machine. Stdout never enters the detail: it holds the token and the certificate key. The command deadlines were raised (30 s per kubeadm command, 15 s for the setup): on a busy machine right after init, starting the transient unit itself ate seconds; the hub's timeout for the token request is 105 s, longer than the agent's worst-case sum.

## v1.23.3 — 2026-11-14

- **A machine's status on the hub no longer sticks for ten minutes, and macvtap machines connect directly from the start.** The auto connection method remembered a failed direct probe for 10 minutes and kept reaching the machine through its host during that time — a path that is dead for macvtap guests: the machine showed as unreachable although it worked, and “stabilized” only when the TTL expired. A failure is now remembered for a minute, every successful connection refreshes the success memory, and a machine created in macvtap gets the “direct” method right away. When both paths fail, the error names both — the direct reason first — instead of the meaningless jump error.
- **The API start-up window after init no longer breaks the cluster build.** The join-token request hung: the agent killed its kubeadm command on the deadline, but only the `systemd-run` wrapper died while the orphaned command kept holding its pipe — no answer ever reached the hub, and all three attempts were wasted. Agent commands under the sandbox now really stop at their deadline (2 s to release the pipes), each token command has its own budget, and the hub's request timeout is longer than the agent's — the error arrives in time, and the retry takes the token.
- **Host preparation no longer reverts the password disable because of a transport hiccup.** The fresh-connection key check is retried up to three times, and the verdict “key login stopped working” is only made when the key is actually refused; a network failure gets an honest line and the same revert.
- **A Traffic Fly apply survives a machine being briefly unreachable.** The tunnel key is requested up to three times with pauses — one machine that lost access in its first minutes no longer aborts the whole map apply.
- **Internal path of the listener: an allow list without dead entries, a checklist without false “!”.** When every node has a tunnel, the list consists of the plan subnet and “who else” — the outward addresses of the hosts are not added, and neither the “host address is not visible from outside” nor the “a macvtap machine arrives from the site egress” warnings are issued. For a gateway with no record in the document, the plan subnet is predicted, just like the address.

## v1.23.2 — 2026-11-13

- **The hub derives the shared address of the internal path itself — the form can no longer leave a cluster with a dead endpoint.** With the checkbox on, the hub puts the gateway's plan address into the spec (the port of the written address is kept), even if the form did not fill the field in: the “auto” gateway is taken when it is the only one, and with several gateways and none named the hub refuses with a clear line (“name the gateway in the form”) instead of quietly building past the listener. The dry run performs the same derivation — the preview matches what the build writes. The gateway's plan subnet is now added to the allow list while the route is built, so the dry run and the preflight show the final list right away: an empty “who else” is legitimate in the internal mode.
- **A retried cluster build no longer multiplies machines.** If the machine of the previous attempt is alive on the host (its record has a real address), the provisioning job finishes it instead of creating a second one with the same name: the creation and address-wait steps are skipped, the nkt install and the profile run as usual, and the log says “the machine is already on the host”. A placeholder record without an address is created anew, as before.
- **Traffic Fly guide: a bare address in the allow list is a `/32` — exactly one source.** “Everyone” for Traffic Fly is an **empty** list, not `0.0.0.0`: an entry `0.0.0.0` would allow only a source with that address, i.e. nobody.

## v1.23.1 — 2026-11-13

- **The internal path to the listener now does what the checkbox promises: the cluster's shared address becomes the gateway's internal (plan) address.** In 1.23.0 the address stayed external and the traffic was bent into the tunnel by marks — but at a gateway behind NAT a packet destined for the external address is not local to the gateway and leaked outside (a hairpin through the router, and timeouts). Now, with the checkbox on, the endpoint is `10.77.N.1:port`: the nodes reach it directly through their `nkt-flyN` (the plan subnet is a neighbour), the gateway DNATs to the pool only packets that arrive from the tunnel at its plan address, and the port is not open outside at all; the gateway plan subnet joins “who else” automatically. Such a cluster is managed through the hub and from the mesh; it has no external kubeconfig. Node joins no longer depend on the route being alive: a control plane takes the token and the certificate key from its own API over loopback instead of the shared address. The `tunnel_via` marking mechanism of 1.23.0 is gone.

## v1.23.0 — 2026-11-13

- **Internal path to the shared-address listener: node traffic never leaves for the external network.** The “Internal path to the listener” checkbox in the cluster form: the nodes reach the shared address (the Traffic Fly gateway's external address) through their mesh tunnel — connections to the listener address and port are marked on the node and routed by the tunnel's routing table instead of the default route through NAT to the outside. The address in the certificates and for external clients does not change — from outside, clients arrive at the same listener as before. The gateway sees such connections from the node's plan address, so the gateway's plan subnet joins the route allow list automatically. The internal path applies to nodes with a tunnel of their own — macvtap machines and host nodes; VMs in NAT or on a bridge take the default route, and the job says so in the log. The configuration is declarative (`tunnel_via` in the Traffic Fly host configuration): an apply of the map rewrites it, and deleting the cluster removes the mark together with the route.
- **The gateway is picked from a list — address included.** Picking a gateway in “Where to listen” fills the “Shared address” with its address (`address:6443`); text typed by hand is not overwritten. The list shows every gateway; the unusable ones are marked with the reason and disabled: “not connected”, “hosts the cluster macvtap machines”.
- **The built-in load balancer is a single machine.** The form creates one HAProxy machine: the cluster endpoint is its real address from the placement subnet, reachable by the nodes through the site router. The HA pair with a VIP is gone from the form: a VIP lives only inside the L2 segment of the balancer machines, and an address invented outside the node subnets is unreachable for them — kubeadm hangs on the token and the cluster comes up with a dead endpoint; fault tolerance of the shared address comes from the Traffic Fly listener. Pairs created before keep working (keepalived with unicast VRRP is retained).

## v1.22.8 — 2026-11-12

- **The built-in load balancer pair no longer holds the VIP twice on macvtap, and the join token survives the API start-up window.** keepalived on the `lb-*` machines exchanges VRRP advertisements by unicast (each machine is given its peer's address): over macvtap, machines on the same host do not deliver each other's multicast, and with multicast VRRP both machines of the pair considered themselves master and held the VIP at the same time — the address jumped between them together with the ARP answers, and nodes landed on an LB with no live backends. The hub retries the join-token request up to three times with a 10 s pause, and the agent's kubeadm commands got their own deadline shorter than the hub client's timeout: instead of hanging until the timeout, the agent answers with an error, and the retries cover the window right after init while the balancer's backends are still DOWN.

## v1.22.7 — 2026-11-12

- **Deleting a VM with “delete the disks too” now really deletes the disks.** `virsh undefine --remove-all-storage` only removes volumes of active libvirt storage pools, while nkt's disks are plain files in `/var/lib/libvirt/images`: without a `default` pool (minimal libvirt installs) virsh silently left them in place while the machine was removed successfully. Now the disk file paths are taken from the domain XML before the undefine, and afterwards nkt removes whatever files remain itself (one `vm.delete_disk` journal entry per file); paths outside the image directory are left untouched and marked as skipped — the checkbox does not become a right to erase arbitrary host files.

## v1.22.6 — 2026-11-12

- **Image downloads survive mirror renames, and the “New VM” window sees every file.** The image name and its checksum are now resolved from the mirror's checksum file at download time by ordered patterns (Debian renamed `genericcloud` to `generic` — the nkt catalog had not caught up and downloading Debian 13 failed with “the checksum file has no line”); the resolved name goes into the job log. The “Image” row of the “New VM” window offers not only downloaded catalog images but also the files of the libvirt disk directory (a file of a busy machine comes with a warning). Image downloads got a visible source: while the hub cache port is open the catalogue is labelled “downloads go through the hub cache”, with a “download bypassing the hub” button next to it — for a guaranteed fresh copy from the mirror.

## v1.22.5 — 2026-11-12

- **The “+ New” button now creates a ready machine from an image by default.** The libvirt VM creation window got three tabs: **“From image”** (the default) — the same form as “create VM” in the “Images” section (an image downloaded on the host, hardware, network up to macvtap, cloud-init user and key, an optional password, templates): the host job prepares the disk from the image, applies cloud-init, defines the domain and **starts the machine**, and the generated private key is shown once; **“Empty disk”** and **“Raw XML”** remain the special-case paths, with an empty qcow2 and the XML review before saving. The form is now shared application-wide: the “Images” section opens the very same one, with no second copy; on the hub the window of every host works through the scope, and creation still runs as a job on the host's agent.

## v1.22.4 — 2026-11-12

- **Creating a VM on the hub machine itself no longer hits “Read-only file system”.** The hub's virtualization (its localhost host) ran `qemu-img` and `virsh` inside its own unit's sandbox: the sandbox escape was given only to the single-host mode, while the hub runs in hub mode, and `ProtectSystem=strict` mounted `/var/lib/libvirt` read-only for it — the rejection did not depend on the machine name and looked like a qemu-img error. The escape is now enabled in every mode except fixtures: it detects the sandbox at runtime, and outside a systemd unit the behaviour is unchanged. The “machine from an image” job never lacked the escape — it receives it directly, which is why on the hub exactly that flow worked.

## v1.22.3 — 2026-11-12

- **The VM creation wizard now shows the real cause of a disk creation failure.** When `qemu-img create` failed, the banner and the `vm.create_disk` audit entry received only the informational “Formatting …” report (stdout): the actual rejection (“Could not create image: …”) went to stderr and was dropped while the text was composed — people saw the report's header instead of the cause. On a non-zero exit, stderr now takes priority in the message, and the audit keeps both streams in full. Pre-checks run before the command: an existing disk file gets a hint about leftovers of an earlier attempt (remove it or pick another name), and a missing `/var/lib/libvirt/images` directory gets a hint about installing libvirt.

## v1.22.2 — 2026-11-12

- **Add-ons: uninstall and documentation links.** In the “Add-ons” window of a ready cluster every installed add-on got an “Uninstall” button — the job runs `helm uninstall` on the first control plane and removes the add-on's entry from the cluster spec (so that growing the cluster no longer prepares nodes for a removed add-on). The namespace, the chart's CRDs and the data are deliberately kept: Longhorn volumes stay in `/var/lib/longhorn` on the nodes, monitoring PVCs stay in their namespace; the full clean-up command is printed in the job log. In MCP, `cluster_addon_uninstall` joins `cluster_addon_install`. Every add-on in the creation form and in the window carries a link to its official documentation.

## v1.22.1 — 2026-11-12

- **“Continue” with a step selection no longer loses the job error.** The `RetryWithParams` error landed in a shadowed variable and never reached the check: the hub answered 200 with `job_id: 0` and switched the cluster to “creating” although no job had been started (that was the CodeQL “useless assignment” — a real defect, not noise). The error is now returned to the client. The gosec “XSS via taint analysis” finding on Kubernetes API responses (JSON pods, YAML kubeconfig) is suppressed with the correct rule **G705** — the earlier annotation named G703 (a different rule, already excluded globally), which is why the alert stayed open.

## v1.22.0 — 2026-11-12

- **Cluster add-ons: a registry of eight.** Besides Longhorn, a cluster can now get **ingress-nginx** (the HTTP/HTTPS entry, a NodePort service on the nodes), **cert-manager** (Let's Encrypt certificates for Ingress, CRDs installed right away), **metrics-server** (`kubectl top` and HPA; built into k3s — rejected there), **MetalLB** (LoadBalancer services on the local network), **kube-prometheus-stack** (Prometheus, Grafana, Alertmanager), **Kyverno** (admission policies) and **Argo CD** (GitOps deployments). Checkboxes in the creation form — each with its own nkt default version; the “Add-ons” window of a ready cluster shows every add-on with its installed version and install/upgrade buttons. Versions come from each add-on's repository `index.yaml` with the `kubeVersion` constraint, the chart tarball is downloaded through the hub cache; node preparation remains only where needed (Longhorn). Host agents need this version: older ones do not know the new add-on names.

## v1.21.1 — 2026-11-11

- **Traffic Fly: a cluster-bound route can now be saved without targets.** The editor saves such a route with an empty pool — the targets are built by the automaton — while the gateway configuration validation required every route to have at least one target and rejected the save before the automaton ever ran: a new bound route could not be created at all (“The gateway configuration fails validation: fly: route … targets”). A bound route with an empty pool stays out of the gateway configuration until the automaton builds the pool (there is nothing to serve yet) — saving and applying no longer fail. The “Kubernetes cluster from zero to first pod” guide gains a **macvtap and built-in load balancer** variation: the creation form, Cilium Ingress, and a Traffic Fly route with manual “host itself” targets (for macvtap the automaton builds “machine on host” targets, and the placement host cannot reach its own macvtap machine).

## v1.21.0 — 2026-11-11

- **“Clusters”: a Kubernetes view per cluster.** The card of a ready cluster got a “Kubernetes” button — the same full object view as the host's Kubernetes tab: pods, workloads, network, configuration, secrets (values — to the administrator, audited), Custom Resources, Helm (releases, rollback, values with diff), port-forward, YAML with diff and history, object creation. Requests go through the new hub proxy `/hub/clusters/{id}/agent/…` to the first control plane: a cluster may span several hosts, and opening a node machine as a separate host is no longer needed. Built-in load balancer machines take no part in the proxy — they run no Kubernetes; API tokens are denied this route by default.

## v1.20.11 — 2026-11-11

- **The Traffic Fly auto-target no longer adds load balancer machines to the pool.** The pool of routes leading into the cluster was built from every machine of the cluster record; an lb machine answers only HAProxy on 6443, so nodePort/ingress targets on it would stay permanently dead. Now the pool holds real nodes only — the same filter as addons and upgrades (1.20.9/1.20.10).

## v1.20.10 — 2026-11-11

- **Cluster upgrades and monitoring no longer take load balancer machines for Kubernetes nodes.** The “upgrade version” job walked every host of the cluster record and died on the lb machine: it has no node object to drain and its agent rejects the upgrade job; the job step count included load balancers too. Now only real nodes are walked (the filter is shared with addons — 1.20.9). In “Monitoring”, lb machines no longer get signed as k8s cluster members.

## v1.20.9 — 2026-11-11

- **Load balancer machines are no longer prepared for addons (Longhorn).** The cluster creation addon step sent node preparation to every machine, including lb-*, and the load balancer agent (which has no Kubernetes) rejected the job with “Kubernetes is not installed on the host” — creation failed. LB machines are now skipped both during creation and when installing an addon onto a ready cluster; volume replica counts are sized after real nodes only; the LB machine cloud-init no longer receives iSCSI/NFS packages.

## v1.20.8 — 2026-11-11

- **Go toolchain raised to 1.26.11:** fixes standard library vulnerability GO-2026-6859 (HTTP/1 server crash due to a MaxBytesReader header race), which was failing the blocking govulncheck CI step. No changes to our code. Also restored the missing UI key `yamlBlocks.parseErrorShort`, so the Cilium values editor now shows why saving is blocked.

## v1.20.7 — 2026-11-11

- **Cilium is installed between node joins and the Ready wait — cluster creation no longer dies on “waiting for the node to be Ready”.** Without a CNI a node is legitimately NotReady, while the Ready wait stood before any CNI existed — both in the node job and in the pipeline — so creation died with exit 1. Now a node job with the Cilium checkbox neither waits for Ready nor installs a CNI (flannel is still installed in the node job when the checkbox is off); nodes register in the API, then a separate host job installs Cilium (install or upgrade by the Helm release, custom values written to a file before the helm command), and only then the pipeline waits for Ready. Load balancer machines get no join steps and are not counted in the Ready wait — they are not Kubernetes nodes.

## v1.20.6 — 2026-11-10

- **Cilium moved to a separate pipeline step.** Cilium installation now runs after the `ready` step (all nodes joined), not as part of the first control plane setup. If the Cilium checkbox is unchecked, flannel is installed instead. This reduces risk: if Cilium installation fails, the cluster remains connected and only the Cilium step can be retried.

## v1.20.5 — 2026-11-10

- **Cilium: fixed re-installation.** Helm release check (`helm status cilium`) instead of DaemonSet: if release exists — `cilium upgrade`, otherwise — `cilium install`. Fixes "cannot reuse a name that is still in use" error on re-run after failed installation.

## v1.20.4 — 2026-11-10

- **Cilium: Helm values configuration via UI.** In the cluster creation form (next to the Cilium checkbox), a "Configure Cilium Helm values" button opens a YAML editor with validation. Default values: `cni.binPath=/usr/lib/cni` (fixes `ContainerCreating` pods on Debian/Ubuntu), `kubeProxyReplacement: true`, `gatewayAPI.enabled: true`, and other recommended settings. Values are passed to `cilium install` via `--values`.

## v1.20.3 — 2026-11-10

- **Cilium: CNI plugin symlink.** After Cilium installation, a symlink `/usr/lib/cni/cilium-cni` → `/opt/cni/bin/cilium-cni` is created. Without it, kubelet on Debian/Ubuntu cannot find the CNI plugin (looks in `/usr/lib/cni`, but Cilium mounts binaries in `/opt/cni/bin`), and pods (longhorn, coredns) hang in `ContainerCreating`.

## v1.20.2 — 2026-11-09

- Version bump: patch release.

## v1.20.1 — 2026-11-09

- Version bump: patch release.

## v1.20.0 — 2026-11-09

- **Built-in cluster load balancer: 1–2 machines with HAProxy.** The cluster creation form now has a “Built-in load balancer” section: one or two machines (HA-pair) with HAProxy, and for HA — keepalived with a virtual IP (VIP). The cluster endpoint = VIP:6443 (HA) or lb-1 address:6443 (single machine); the Traffic Fly listener is not needed — the hub skips it.
- **HA-pair with keepalived: master and backup.** When two load balancer machines are selected, the hub generates keepalived configs with priorities (100/90); the VIP floats between them when HAProxy is down (checked via `killall -0 haproxy`). The first machine is master, the second is backup; re-running the balancer step regenerates the configs.
- **HAProxy parameters are configurable.** Connect/client/server timeouts, max connections, stats web interface port, balancing algorithm (source-hash for API, round-robin for ingress) — all in a collapsible form section with sensible defaults.
- **The pipeline accounts for the load balancer.** New steps `vm:lb-1`/`vm:lb-2` and `lb` (HAProxy/keepalived installation). The `lb` step depends on the control plane machines (their addresses are needed), and `cp1` depends on `lb` — kubeadm init cannot pass without a live endpoint. The balancer appears as a separate row in the steps window.
- **DHCP reservation — a hint in the form.** In macvtap mode, the machine gets an address via DHCP; the form reminds the operator to reserve the address on the router by MAC, so VIP and lb-1 address do not change on reboot.

## v1.19.0 — 2026-11-08

- **The cluster creation plan is a checklist: “Create cluster” opens a second form step with the steps window.** Every action is visible per node before anything starts: the host checks, the tunnel between hosts, each node's machine, the shared address listener, the first control plane, each node's join, waiting for `Ready` with the port forward and the kubeconfig, the addons. Anything unneeded can be unticked — the job does not run an unticked step and writes “skipped” into the log.
- **“Try again” opens the same window, with the completed steps unticked.** What an invisible job state used to decide, the operator now sees and edits: steps can be added or removed, and the continuation is not lost (the new job takes the addresses and machine ids from the old one's resume state). The “Continue” button on the card of a failed cluster goes through the same window.
- **A node that “reported success but never joined the cluster” can be forced in again.** Re-ticking a completed destructive step (the first control plane, a node join) runs it with a node reset: `kubeadm reset` before init/join (for k3s — the uninstall script), the “already initialized/joined” guards do not fire, and the role is installed from scratch. The window marks such a step “with a node reset” — it is never repeated silently.
- **Dependency conflicts are highlighted on the spot.** A join without the first control plane, addons without `Ready`, a machine without the tunnel in wireguard mode — such steps turn red and “Continue” stays disabled until the conflict is gone; the hub validates the choice on the receiving side too (API, script): an empty choice, an unknown step and a conflict are all rejected.
- The “listener is deployed” mark became independent of “the first control plane is installed”: if init failed after the listener, repeating cp1 no longer requires re-deploying the route. Jobs created before the steps window existed, and “+ worker”, keep working the old way.

## v1.18.2 — 2026-11-08

- **The listener for the shared address now leads macvtap nodes through their hosts, not their machines.** A placement host cannot be reached by network at its own macvtap machine — that is the macvlan limitation — yet a "machine" target made the gateway look up an address the host cannot see. A macvtap node is now a "the host itself" target: the gateway goes to the host's own record in its tunnel, and the hub writes in the log which targets it built and why. If no target serves through the listener, the job stops before the cluster addons (Cilium and the rest) instead of after them; some targets serving is a warning, not a failure.
- **The reason the shared address does not work is now in the log.** The hub used to wait for the first control plane only and stay silent about the rest. Reading the gateway's summary it now explains every target: dead — with the error its check last returned, drained — separately, missing from the route or no route in the summary — in the same words; and one more line when not a single connection went through the route: the address the node arrives from is not on the allow list.
- **A node in macvtap arrives at the gateway from its own site's address, and the hub says so up front.** The allow list is built from the outward addresses of the placement hosts, while a macvtap machine takes its address from its own network's DHCP, so it does not always match the host. The hub does not guess it and never adds foreign addresses: there is a checklist item in the dry run, a line in the job log and a hint under the "who else" field — a mismatch is added by hand. Liveness is checked from the gateway, so "the target is alive" still does not mean "the node is allowed in".
- **A drained target is not quietly brought back.** Draining on the Traffic Fly map is a person's decision: the next apply keeps the route with it and the job says so, instead of silently undoing the drain and putting the node back into balancing.

## v1.18.1 — 2026-11-08

- **A macvtap machine reports its address on its very first boot.** The address used to appear only after a manual reboot: cloud-init installs `qemu-guest-agent` as a package but never starts the service — installed under cloud-init it stays disabled, so the host could only ask for the address from the second boot on. Now the machine gets a first-boot script along with the package that enables the agent: the address is known right away and no reboot is needed.
- **A silent agent is now named as a silent agent.** A machine in macvtap stands outside libvirt networks: there is no DHCP lease there and no row in a bridge's ARP table either — only the guest agent reports the address. "The network has no DHCP lease" sent the operator looking for a DHCP server that does not exist in this mode; now the job log and the host window say "the guest agent does not answer" and put virsh's own reply next to it. The change is visible once the host's agent is updated: a machine created by an older agent starts the agent on its next boot — right away if the service is already installed there (`systemctl enable --now qemu-guest-agent`), or after one reboot.

## v1.18.0 — 2026-11-08

- **A new machine network — macvtap: the machine is plugged straight into a host device, past the host's bridges and libvirt networks.** For the case where the machine needs an address in the hosts' own network and the host has no bridge — for example a kubeadm node that peers must reach by a real address.
  - The machine dialog and every cluster placement row list the host's devices that are up, with their addresses (`eth0 — 192.168.1.5`): there can be two or more, and a bare “eth0” does not say which network the machine lands in. Service devices — tunnels, bridges, libvirt networks, `lo` — are not offered. On creation the host checks the device again and refuses it by name: missing, not up, a loopback, or already a macvlan/macvtap.
  - The price of the mode: **a host cannot talk to its own macvtap machines** — a Linux limitation, not a setting. So port forwarding from the placement host into them is not offered, and when the shared address's gateway stands on such a host the hub skips the listener and says why in the job log.
  - **The network administrator pins the machine's address** — a DHCP reservation by MAC or a static address on the node: there is no libvirt network with reservations here, and the next lease would move the address and drop the node out of the cluster. The hub reads the address from the guest agent, hands it to kubeadm as `--node-ip` and the advertise addresses, and writes its own line into the creation log.
  - In scripts: `network macvtap` and `nic DEVICE` — as an argument or in a placement row; the Kubernetes clusters guide carries the details.

## v1.17.38 — 2026-11-08

- **Retrying "install role" no longer sticks on a half-finished node.** When `kubeadm join --control-plane` broke at the etcd check (`error execution phase check-etcd`, `no route to host` to a peer's address), the node kept the control plane manifests on disk, and the second attempt refused: `[ERROR FileAvailable--etc-kubernetes-manifests-kube-apiserver.yaml] … already exists`. You had to log into the node and run `kubeadm reset` by hand.
  - Whether the node is ready is decided by its manifests. Apiserver manifests without `etcd.yaml` mean a half-finished join: the node is reset and rejoined. "Already joined" is only said when the node did become an etcd member (or when it is an ordinary worker). The previous check — is the kubelet running — passed on such a node and left the step green with a broken control plane.
  - Cleaning the state no longer fails silently: plain `kubeadm reset -f`, then the same without removing the etcd member — that phase is exactly what does not pass when etcd is unreachable, and the reset aborted there, cleaning nothing — then node cleanup alone. The output stays in the job log; if the state cannot be removed the step fails with a reason instead of pretending it cleaned.
  - The fix is on the hub's side: no agent update on the node needed, just rerun the failed job.

## v1.17.37 — 2026-11-07

- **One deleted host no longer switches Traffic Fly off.** Applying tripped over the host step whenever the applied state remembered a host that is no longer in the inventory, and it failed before reaching the gateways: the map stayed unapplied, a new cluster route stayed grey (“no data from the gateway”), and the applied state could not clean itself — it is only written at the end of a successful run. The loop closed on itself: however many times you press Apply, the same line — “Host : host not found: not found”, the name empty because a deleted host has none.
  - A deleted host is now dropped while the state is read: there is nowhere to revoke its configuration, the apply moves on, and the state written at the end clears the list for good. The journal names which hosts were forgotten (`#17`) — it does not happen silently.
  - A host that is still in the inventory but does not answer exactly when its configuration is being revoked (every one of its targets left the map) is no longer a refusal: a journal line, the rest of the map applied, and the host stays remembered so the next apply retries — configuration it still holds means tunnels still up on it. Where the map still wants the host — pushing a configuration rather than revoking one — the refusal stays: half a map applied in silence is worse than an unreachable host.
  - Refusals name their subject where there was nothing to name before: the route, the target and `#17` instead of an empty name; a target pointing at a deleted host is reported by route and target rather than as a bare “not found”.

## v1.17.36 — 2026-11-07

- **What a script's answer field is, `param` itself says — not the dialog.** In 1.17.34 host autocompletion went to every non-secret question, so the host list appeared in a password field, in a "number of copies" field, in anything else. There was nothing to guess from: a non-secret parameter has exactly one flag ("not a secret") and it says nothing about what the value should hold. Now the script writes the field kind: `param NAME "address of the new server" host` gets the list of hub host names and addresses (free text still accepted), `param NAME "database password" secret` gets a password field with what you type hidden, and with no flag the field is plain. The host list is fetched only where it is needed: the script dialog no longer pulls `/hub/hosts` for a script that asks for nothing with `host`.
  - The prompt became required and is always quoted: `param NAME` and `param NAME secret` are errors. Otherwise a bare `secret` cannot be told apart from prompt text, nor a flag from a value. An empty `""` is a prompt too: the field stays unlabeled as its author wrote it, while the "question not answered …" refusal and the "what will be asked" list name the parameter instead of naming nothing.
  - One flag: `param NAME "…" secret host` is an error, and an unknown word after the prompt is an error listing what exists. Flags live in one list in the parser, which is also where the refusal's list comes from, so a new flag cannot drift away from the error text.
  - Values leak no further than they did: the step line in the plan and in the journal keeps `${NAME}`, and the real value is substituted only into the command that goes to the host — exactly as with `set NAME ask`.
  - **Compatibility.** Parsing of lines whose prompt is already quoted (every example in the repository and in the docs) does not change, but a field without a flag is plain again: the host list that 1.17.34 gave to all non-secret questions now has to be asked for with the `host` flag, and a password field with `secret`. Example scripts, the "Script commands" page, the guide and the instruction the assistant writes scripts from were updated in the same commit.

## v1.17.35 — 2026-11-07

- **A dead assignment in target-address resolution is gone (CodeQL `go/useless-assignment-to-local` #361).** In the branch where the machine was missing from the host's cached snapshot, its state was assigned and immediately overwritten after the fresh scan — the first value was never read. No behavior change: the refusal still describes what the host saw after the fresh scan (state, where the address was looked for, snapshot age).

## v1.17.34 — 2026-11-07

- **A Traffic Fly route finds the machine even when the host's snapshot lost it.** A VM target's address used to come only from the host's machine list — a snapshot refreshed once per `NKT_INVENTORY_INTERVAL` (5 minutes by default) that looks at nothing but a libvirt network DHCP lease and the ARP table. A machine that appeared or moved after the snapshot is invisible there, so a route to it was refused while the hub had the address in hand: a cluster node and any machine the hub created sits in the hub's own host list with the address the hub reaches it by.
  - The hub now checks its own record of the machine first; no record — the host's snapshot; nothing there either — the machine list is rescanned on the spot instead of waiting for the next inventory run.
  - The refusal split into two: "`NAME` is not in the host's machine list (machines listed: N)" and "it is in the list but has no IPv4 address (state: …; the host looked for the address in: lease, arp; snapshot taken …)". The single old line "No address for target (is it running?)" answered neither "is the machine visible at all" nor "what was used to look for it", so the cause had to be hunted blind — including in a guest agent that inventory never asks.
- **A cluster node in a NAT network gets its address pinned by a DHCP reservation.** When the hub creates a node's machine that is not on a bridge (NAT and WireGuard modes), it immediately asks the host to pin the current address to it — a reservation by MAC in the libvirt network, written to the live network and to its description. Without a reservation the machine's address is a lease that expires: one reboot and the address changes, while Traffic Fly routes, the port forward and the kubeconfig still point at the old one. If pinning fails (the network does not answer, the machine has no address yet) the creation log carries a warning and the node is not abandoned.
- **Script run answers autocomplete the hub's hosts.** A `param NAME "hint"` question — "target host (IP or name in the hub)", say — used to be typed by hand although the hub knows every name and address, and one typo costs a job that trips on its first `on …` step. The field now offers a list: the host name and its address as separate entries (a parameter goes either into `on NAME` or into `host NAME ADDRESS`, and one dialog field does not tell which), filtered by what you type, and free text is still accepted — a script registers a new host more often than it picks an existing one. Secret answers (`password ask`, `set … ask`, tokens) stay password fields: there is nothing to suggest there, and the value should not settle in any list. One and the same field in the "Scripts" window and under a script the assistant proposed.
- **Compose stack directories are configured on the host.** `NKT_COMPOSE_ROOTS`, comma-separated (`/home` and `/srv/compose` by default): the config editor used to recognise compose files in those two places only, so a stack an operator keeps, say, under `/opt` was refused outright. The profile stack directory (`/srv/compose`) stays allowed however much the list is shortened — profiles deploy into it, and a setting that undid that would break deployment, not the editor. The "path is outside the allowed directories" refusal now names the directories you may write to, not only the path you hit.

## v1.17.33 — 2026-11-07

- **Hovering a hint no longer moves the field.** Where a field's caption is wrapped in a tooltip, pointing at it dropped the caption into the same line as the field and slid the field to the right, pulling its neighbours along. You can see it in the Traffic Fly route window on "Port on the node", "Port to" and the limits, but the rule was global: any window where a field caption sits inside a tooltip jumped.
  - The cause is how the interface tells its own captions from antd's labels: it used to look for `ant-` anywhere in the class name, while antd marks the element with the hint's state class while the hint is open (`ant-tooltip-open`, or `ant-popover-open` for a popover). The rule switched off exactly when you hovered and came back when you left — hence the double jump.
  - The exclusion is now the exact list of labels antd draws itself: checkbox, radio, radio button, segmented item and a required form caption. A state class can no longer switch the layout over.
  - Without hovering nothing looks different: the route window was re-shot and compared with the previous screenshot — only the alert counters in the side menu differ.

## v1.17.32 — 2026-11-06

- **A machine name now takes one line in the hub log.** When machines were imported from the list a host had shown, the warning "could not inherit apt-via-hub" wrote the machine name into the log as it came. The name arrives from two sides the hub trusts: the request and the host itself. A name carrying a line break split one log record into several and put arbitrary text into them (CodeQL pointed this out — the `go/log-injection` alert). Line breaks are cut out of the name, the same way the create-machine window already did it. Site checks and deployments are untouched.

## v1.17.31 — 2026-11-06

- **A site can now be checked at a path you name, not at the root.** When a web interface does not live at the root, the root often answers 404, and the old rule ("any answer except 5xx") called that a success: the deployment said "the site answers" while the interface never came up.
  - New field — **"Check path"** in the site window, and `check: /ui` in a pipeline's `site:` block; empty means the root "/", exactly as before.
  - With a named path, success means the path **opened**: 2xx and 3xx, plus 401 and 403 (the interface is alive and asks for a login — which is just what `/ui` gives behind authentication). 404 and 5xx get their own log line: "the site answers, but `/ui` returns HTTP 404: the path did not open".
  - Without a named path nothing changes: any code except 5xx still passes, otherwise a redirect or a 404 at the root would fail deployments that work.
  - The hub uses that path for the "Check" button, for the deployment dry run, and for its once-a-day certificate expiry walk. With an edge in the "outside checks" role the path travels to the edge and comes back in the answer: an edge of an older release does not know the field, so the root counts there.
  - The path shows in the "From outside" column next to the response code, so a "401 at /ui" is not a puzzle.

## v1.17.30 — 2026-11-06

- **The walkthrough "A Kubernetes cluster: from zero to the first pod" now covers both flavors.** It only knew kubeadm with Cilium Ingress and taught listing route targets by hand — on a k3s cluster outside access did not come out of it.
  - The ingress branch: on **k3s** Traefik comes with k3s itself (nkt does not disable it), `ingressClassName: traefik`, the target port is **80** of the node; on **kubeadm** it is Cilium Ingress with `host network`, `ingressClassName: cilium`, port **8080**.
  - The route step is the **"Cluster"** field: the automation builds the targets from the cluster's nodes instead of three hand-typed targets, with "Port on the node" and the hint that this pool is not edited by hand. The route screenshot was retaken.
  - "If it doesn't work" gained what people actually hit: `cilium status` without a kubeconfig answers with `localhost:8080` errors that check nothing; on k3s `ss -ltn` shows no `:80` listener while the node's address answers — that is normal; an `ingressClassName` of the other controller means silence from outside; `kubectl exec`/`logs` of one node failing with `502 while dialing …:10250` while the node is `Ready` is the agent tunnel on k3s, not the network.
  - Check the ingress controller and the target port through the node's address: `127.0.0.1` may not answer at all.

## v1.17.29 — 2026-11-06

- **Helm and the Longhorn chart now reach the node through the hub.** The add-on was the one cluster step that could only ask the internet itself: on a node without outbound TCP (Cilium replacing kube-proxy in the host's NAT network) the `get.helm.sh` download hung for two minutes and failed the job with code 28, while apt, k3s and the Cilium CLI were happily downloading through the cache.
  - `helm` installs the same way everything else does, and the Longhorn chart arrives as its own step and stays on the control plane at `/var/lib/nkt/addons/longhorn-<version>.tgz`: an update reuses it, and it leaves for the internet once for every node (a path with the version in it the cache treats as immutable).
  - The step is optional: if the chart does not arrive, the install takes `longhorn/longhorn` from the repository as before, and with the cache open `helm repo add` and `helm repo update` run through the hub proxy. The proxy is set on those commands only — the install step talks to the cluster's API server, and a shared `HTTPS_PROXY` would route that request through the hub.
  - “Also prepare” in the dry run now puts both the helm archive and the chosen Longhorn chart version into the cache.
  - Nodes without a hub cache install exactly as before: the same commands, no extra step, no proxy.

## v1.17.28 — 2026-11-06

- **A Traffic Fly route's target pool now follows the cluster.** A route gained a “Cluster” field: a route bound to a cluster takes its targets from the cluster's nodes — a node arrives, a target appears; a node leaves, the target goes. Otherwise client traffic silently runs into a machine that is no longer in the list, and removing that machine from the hub leaves the route untouched.
  - The target port is the one a person names in “Port on the node”; when it is not named it follows the kind of the route — the client ingress for `http`/`https`, the route's own port for `tcp`/`udp` (a NodePort passes straight through).
  - The rewrite uses the same mechanism as a deployment: a diff, a smooth drain of the previous targets, apply, and a check that the address answers. It runs from the cluster creation job, from the deletion job (its routes lead nowhere, so they come off the map), from the minute watch over the map, and from a button: “Traffic Fly targets” on the cluster card, “Check targets” inside the route.
  - The shared address listener is not rewritten by the automation: it carries control planes only and has its own targets.
  - What the automation cannot judge is a log line, not a failed job: no ingress set, the cluster is gone, no nodes yet. Creating a cluster must not die because of the Traffic Fly map.
  - Over the API — `POST /api/hub/fly/cluster {"cluster":"lab"}` (with no name, every cluster that has bound routes); the cluster list now reports `fly_routes` for each cluster.

## v1.17.27 — 2026-11-05

- **The shared control plane address got its listener and a form field.** The hub does not build a load balancer of its own — Traffic Fly is one: a route `api-<cluster name>` on a gateway whose targets are the cluster's control planes. The listener goes down **before** the first control plane — at the end of `init` kubeadm waits for the API exactly at the shared address (the `apicheck` phase), and without a live address `init` does not pass no matter how the API listens locally — and it is removed by the cluster deletion job.
  - It is put where the address points: equal to a gateway address, or one of its A records. Your own VIP and someone else's balancer are left alone — the step logs that the address is served outside the hub and the job continues.
  - The cluster dialogs get a “Shared control plane address” field, “Where to listen” and “Who else”; the form now offers three control planes for kubeadm too (without an address creation does not start). Over the API these are the `endpoint`, `gateway` and `allow_extra` fields; in a script — the `gateway` and `allow` parameters of the `k8s create` step.
  - The allow list is mandatory: a gateway address is an entry to kube-apiserver and through it to the etcd of the whole cluster. The hub puts the outward addresses of the placement hosts in it plus whatever a person added; an empty list at Traffic Fly means “everyone”, so an empty list is a refusal. A host behind NAT, whose address is not visible from outside, is logged with “!” — its nodes would be locked out.
  - The dry run shows the listener: the gateway and its address, the port and targets of the route, the allow list, and whether the port on the gateway is free.

## v1.17.26 — 2026-11-05

- **kubeadm now takes three control planes — through a shared address.** The hub used to refuse them outright ("k3s only"). A kubeadm cluster with three control planes is created when a shared address is given: the `endpoint` field of the cluster API, the `endpoint` parameter of the `k8s create` step — "HOST" or "HOST:PORT", port 6443 by default. Nodes join the cluster through it and the kubeconfig is issued through it, so the address in the cluster card becomes the address of the cluster rather than of one node; kubeadm puts it into the API certificate of every control plane itself.
  - Without a shared address, three control planes are refused instead of silently building a cluster that hangs on the first node. k3s does not accept the field: there a node joins the address of a specific server.
  - The certificate key for joining an extra control plane is taken before every join and checked as a whole (64 hex characters). Before, the hub took "the last word" of the output and stayed silent on failure — the node got an empty `--certificate-key` and failed on the machine with an unhelpful "invalid value".
  - Cilium with kube-proxy replacement gets the API address from the endpoint, its port included.
  - The dialogs have no such field yet: the forms still offer three control planes for k3s only. The 6443 listener on the placement hosts — the thing that will give this address a name — is the next step.

## v1.17.25 — 2026-11-05

- **A retried failed job no longer dies at the Cilium step.** The install step asked whether Cilium was already up with `cilium status --brief`, but `--brief` is not a `cilium` CLI flag at all — it belongs to `cilium-dbg` inside the agent pod (measured on v0.20.2: "unknown flag: --brief", exit code 1). The command failed every time, so `cilium install` ran on every pass of the job — and where Cilium was already installed it did not "upgrade" anything, it errored: that is a `helm install` over a release name still in use ("cannot reuse a name that is still in use"). A retry therefore tripped over the working Cilium and never reached the readiness wait. The check now looks at `ds/cilium` in `kube-system`: if it exists the install is skipped, if not it runs as before, and `cilium status --wait` stays in both cases.

## v1.17.24 — 2026-11-05

- **apt through the hub now covers `https` and reaches machines.** The apt config named the auto-detect script for `http` only, while apt asks for every scheme separately (measured on apt 3.0.3): `https` mirrors — both `deb https://…` and the base behind `mirror+file`, which is what the Debian machine image ships — never reached the script and downloaded past the cache, silently, with no error.
  - The config now has both lines; the "bypass the cache" retry clears both as well, and clears them with an empty value: `Proxy=DIRECT` does not override auto-detect — for apt the script wins.
  - A machine the hub creates takes the "apt via hub" checkbox from the host it runs on: the reverse-forward session goes to the machine itself (through its host when there is no direct path), so the machine's virtual network stays closed to the outside. The checkbox is turned off and back on in the machine's own form.
  - A cluster node whose outbound TCP went silent after Cilium gets enough from this: apt goes to the hub instead of the internet.

## v1.17.23 — 2026-11-05

- **Longhorn packages now arrive with the machine instead of being downloaded on a ready node.** `open-iscsi` and `nfs-common` were installed as the last step, that is after Cilium had replaced kube-proxy. In a host's NAT network that is a trap: by then the node's outbound TCP can be silent while ping and DNS still answer, so `apt-get update` hung until the job timed out and the log said “operation timed out” instead of naming the cause. Those two packages are now part of cloud-init on the machine's first boot, where TCP still works; the prepare step checks them with `dpkg -s` and only reaches for apt when they are missing (a node that is a host itself, machines of older clusters) — with retries=0, eight-second timeouts and one readable line in the log.

## v1.17.22 — 2026-11-04

- **Build dependencies raised per published advisories.** `golang.org/x/net` 0.60.0 → 0.62.0, the release that closes two advisories in its `html` subpackage: an XSS through `childTextNodesAreLiteral` (CVE-2026-97045) and quadratic complexity when coalescing adjacent text nodes in `addText` and `fosterParent` (CVE-2026-78661). nkt imports only `idna` from `x/net`, but the scanner compares whole module versions and a normal tagged fix now exists, so there was somewhere to go. The rest of the family moved along: `x/crypto` 0.58.0, `x/term` 0.47.0, plus indirect `x/text`, `x/sys`, `x/sync`, `x/tools`. The version line in `THIRD_PARTY_NOTICES` had gone stale — corrected.

## v1.17.21 — 2026-11-04

- **The dependency scan no longer flags an unused package.** Trivy marked `golang.org/x/crypto` vulnerable because of its `openpgp` subpackage, which nkt has neither in code nor in documentation: the scanner only looks at the module version in `go.mod`. A justified entry went into `.trivyignore` — the same way the three earlier container-manifest checks were set aside.

## v1.17.20 — 2026-11-04

- **The change history points at commits that exist again.** The history was rewritten last autumn — trailer lines were stripped from commit messages — so every change got a different hash while `CHANGELOG.md` kept naming the old ones. Once the old branches were deleted those links went dead. 893 entries now carry the new hashes, taken from the equivalence map: same link length, edit descriptions untouched.

## v1.17.19 — 2026-11-04

- **Build dependencies raised for published vulnerabilities; neither one reached hosts or the hub.**
  - `follow-redirects` 1.16.1 → 1.16.2: sensitive headers declared by the caller (its own API keys) were not stripped on a cross-origin redirect when the list came from another realm — created through `node:vm`, for instance. The package only appears in the dev tree of the n8n node tests: npm gets `dist` alone, with no dependencies.
  - `vite` 6.4.4 → 6.4.5: the dev server served files blocked by `server.fs.deny` once the request added `?raw` or `?import&url&inline`. The published site is static on GitHub Pages — no dev server runs there.

## v1.17.18 — 2026-11-04

- **The secret scan no longer goes red over fake keys in plugin tests.** The weekly gitleaks run found a private key in `examples/connector/deploy/test_plugin.py` again — the same fake key silenced in 1.15.4, but in another commit: suppression by fingerprint is tied to a commit and a line number, so a rewritten history mints a new one. Plugin test mocks (`test_plugin.py`) are now exempt from the scan the way `_test.go` files are — a path mask covers the whole history.

## v1.17.17 — 2026-10-27

- **The rgstr plugin 1.1 — for rgstr 1.10.**
  - Image vulnerabilities: the worst severity on repositories and tags, a tag's Trivy scan report (critical first), “Scan”, blocking pulls of vulnerable images in a project.
  - Cache projects of Docker Hub and other registries — when creating a project, in the window and with `rgstr project NAME proxy URL`.
  - A “Backups” section: target, schedule, last success, error, archives, “Back up now”.
  - New findings: scanning off or failing, critical vulnerabilities, backups off, failed or late, a cache reaching its upstream over HTTP. The summary shows LDAP and OIDC.
  - Commands `rgstr scan`, `rgstr backup run`, MCP tools `rgstr_vulns`, `rgstr_scan_run`, `rgstr_backups`, `rgstr_backup_run`, `rgstr_project_block`. With older rgstr the plugin works, just without the new sections.
- **The rgstr example** — image 1.10.1, vulnerability scanning on, a Docker Hub cache and S3 backups through pipeline `env` variables.
- **The “rgstr and rgstroperator in nkt” article** is updated for rgstr 1.10.1 and operator 0.5.1: scanning, cache and backups on a host; operator backups (S3, Longhorn from cluster add-ons, VolumeSnapshot), an rgstr cluster on PostgreSQL and S3, LDAP/OIDC sign-in; what to keep in mind in a client namespace.
- **Security:** the hub refuses a token's `Registry` with `backup.method: Longhorn` — the operator would create a `RecurringJob` outside the client namespace.

## v1.17.16 — 2026-10-27

- **Longhorn in clusters.** Block volumes replicated across nodes — a checkbox when creating a cluster, like Cilium.
  - The chart version can be chosen: the latest patches of recent branches from the Longhorn repository; versions that do not fit the cluster's Kubernetes cannot be picked. Without a choice — the nkt default (1.12.1).
  - The hub prepares every node itself (open-iscsi, nfs-common, iscsid), installs the chart and makes Longhorn the default StorageClass; replicas — one per node, at most three. Workers added later are prepared automatically.
  - In a script — `k8s create … addon longhorn[=VERSION]`, in the API and MCP — the `addons` field; own token clusters can use it too.
- **The “Add-ons” button of a ready cluster.** Shows which Longhorn version is installed, installs it on a running cluster or upgrades it — as a job. Upgrades go forward only and no further than the next minor branch, as Longhorn requires.

## v1.17.15 — 2026-10-27

- **Your own rgstr image registry.** A new pipeline example “rgstr — image registry” and the catalog plugin `rgstr`.
  - A summary with findings: login off, no TLS, a temporary password, low disk, garbage collection off or failed, no retention policy, open metrics, a robot pushing to every repository.
  - Repositories and tags, projects with quotas, robots, retention policies (edited as text with a diff), garbage collection, webhooks, the audit log; `rgstr …` commands and MCP tools.
- **A registry robot straight in as the pipeline's registry key.** A plugin can now put a secret not only into `.env` but into the pipeline's “Secrets” → “Registries”: the variable field `@registry`. Nobody sees the secret; the pipeline pulls images with this key.
- **Operator resources for clients.** A cluster has “Client resources”: which CRDs clients may create in their namespaces (for example, the rgstroperator `Registry`). The rights are added to the `edit` role; Kubernetes, RBAC, networking and Cilium groups are never given. What the operator creates for a client passes the same admission policies.
- **Two new help articles.**
  - “rgstr and rgstroperator in nkt” — a registry on a host, the operator in a cluster, a client's registry in their own namespace, published through Traffic Fly; script, API and MCP examples.
  - “Writing a plugin step by step” — a walkthrough of the tutorial plugin `rgstr-lite`, which you can download and upload to your hub.

## v1.17.14 — 2026-10-27

- **Mail from token machines is closed by default.** Outbound port 25 from token networks is closed: spam would leave from the host's address. The “allow mail” checkbox in the token's permissions opens it at once on all hosts of its machines and LXD instances. Checked on live traffic.
- **Bandwidth and disk of token machines.** New per-machine limits: network (Mbit/s), IOPS and disk MB/s.
  - An empty limit takes the hub's default: “About” → API tokens → “Machine limits by default”, initially 100 Mbit/s, 1000 IOPS and 100 MB/s.
  - How they are applied: KVM — in the domain definition, LXD — on the network and root disk (without IOPS). New values apply to machines created after saving.
- **Snapshots in the disk limit.** Each snapshot reserves the machine's disk size in the token's disk total — it can grow that much. Over the limit — refused. The reserve goes with the snapshot, the machine or a reinstall.
- **Fixed:** since 1.17.7 the usage reconcile removed token LXD instance rows every 10 minutes. The limits and the right to manage the own instance were lost with them. Instances are now checked against the LXD list, and snapshots by their machine.

## v1.17.13 — 2026-10-27

- **Traffic Fly for a client namespace.** An administrator sets a cluster's “Client ingress” once: a node and the HTTP port of the ingress controller.
  - A token publishes its namespace by a name in its domain: an HTTPS route with a certificate on the gateway goes to that ingress, and the client's Ingress with the same name sends it to the service. The admission policies refuse an Ingress with someone else's name.
  - **Where:** the API `/hub/own/fly` (`cluster` and `namespace` instead of a machine), MCP `fly_own_add` and a new script command `fly own NAME cluster CLUSTER namespace NS`.
  - **For a machine:** `fly own NAME machine MACHINE port PORT` — a route to an own machine.

## v1.17.12 — 2026-10-27

- **A client namespace is protected in the cluster itself**, not only by hub checks: the client works with its own kubeconfig directly.
  - **Where:** only in a cluster with Cilium (it enforces network policies) and Kubernetes 1.30+. A token's own cluster now always runs Cilium.
  - **Admission policies (ValidatingAdmissionPolicy):**
    - Service — only ClusterIP. `externalIPs` can hijack other addresses, `NodePort` opens a port on every node, `LoadBalancer` takes addresses from the administrator's pool — all refused;
    - Ingress, HTTPRoute and GRPCRoute — only names in the token's domain; no domain — none. Gateway — refused;
    - the client neither sets its own network policies nor changes ours: policies add up, so its own would open what ours closed.
  - **Egress:** cluster DNS, its own namespace and the internet — without private networks, the metadata address and port 25.
  - **Ingress:** from its own namespace, kube-system and Cilium ingress.
- **A token “allow mail” checkbox** — opens port 25.
- **Hub manifest checks** — the same rules, plus `hostPort`, `capabilities.add` and `procMount`. The token's preset namespaces also get Pod Security `restricted` and the policies.
- **The Security guide:** a new “Client machines and clusters” section. Fixed the claim that Kubernetes is entirely closed to tokens. The “Hub hosts” page now covers the port pool.

## v1.17.11 — 2026-10-26

- Fixed findings of the code security checks (CodeQL, gosec): machine sizes are bounds-checked before number conversion (the API and `vm resize` in scripts), and a file size in an own plugin's zip is checked before conversion to a 64-bit number.

## v1.17.10 — 2026-10-26

- **The client sees its own limits.** `GET /api/hub/tokens/self/usage` and the MCP tool `my_usage` (for any token) show the token's limits and usage: CPU, memory, disk, machines, pool ports, own Fly routes, namespaces and clusters. The usage rows and allowed actions are there too.
- The administrator's token window now also shows the counters of ports, Fly routes, namespaces and clusters.

## v1.17.9 — 2026-10-26

- **A token's own cluster.** With the “own Kubernetes cluster” action and a new “own clusters” limit (empty — none) a token creates k3s on its own machines.
  - **Layout:** `single` (one machine) or `cp1` (a control plane and workers), all nodes on one host (the hub can pick it), in the token's network under the nftables rules. The nodes are token machines: the count and limits are shared.
  - **Access:** the cluster API opens on a port of the host's pool; without a pool — refused. The kubeconfig (`cluster-admin` of the own cluster) is issued once through the API.
  - **Deletion** removes the cluster with its machines, usage and port.
  - **In a script,** `k8s … create` run by a token follows the same rules.
- **MCP:** `k8s_own_clusters`, `k8s_own_cluster_create`, `k8s_own_cluster_delete`.
- Deleting any cluster now also releases its machines from token usage.

## v1.17.8 — 2026-10-26

- **An own namespace in a shared cluster for a token.** A new “own namespaces” action and an “own namespaces” limit (empty — none).
  - **Creation.** The token creates a namespace in an allowed cluster. An existing namespace is never taken over.
  - **What the hub sets:** Pod Security `restricted` labels, a quota and LimitRange from the limits, a NetworkPolicy “ingress only from this namespace” and the service account `nkt-client` with the `edit` role in it only.
  - **kubeconfig.** Returned once through the API (not MCP); a reissue disables the old one.
- **What else works in an own namespace:** the token's manifests, pod logs and helm. A chart is rendered on the cluster and passes the same checks as a token manifest — cluster-wide kinds and node access are refused.
- **MCP:** `k8s_own_namespaces`, `k8s_own_logs`, `k8s_own_helm`, `k8s_own_namespace_delete`.

## v1.17.7 — 2026-10-26

- **LXD on a par with KVM machines — for an administrator and for a token “by permission” with the “machines” action.**
  - **What:** a container or an LXD machine (created as a job), start, stop, restart, snapshots, vCPU and memory (applied live), disk (grows only), deletion.
  - **For a token:** its own instances only. They count as machines — the count and limits are shared with KVM, and with limits set, sizes are required. They live in the token's LXD network under the same `nkt_isolation` nftables rules, unprivileged and without nesting regardless of the LXD profile.
  - **Where:** the API `/hub/hosts/{id}/lxd/…` and the MCP tools `lxd_instances`, `lxd_create`, `lxd_power`, `lxd_snapshot…`, `lxd_resize`, `lxd_delete`.
  - **Not yet:** pool ports and Fly routes for LXD instances — they remain for KVM machines.

## v1.17.6 — 2026-10-26

- **The hub picks the host for a new machine.** When machine creation (API `/hub/vm/provision`, MCP `create_vm`) has no `host_id`, the hub chooses the host:
  - **which fit:** online hosts with KVM and a running libvirtd that have enough free memory and disk space with a margin. For a token — also within its scope and per-host limits;
  - **which is chosen:** of those, the host with the most free memory;
  - **if none fits** — a refusal with the reason for each host.
- The host's machine-readiness check (`/api/vm/preflight`) now also reports free memory.

## v1.17.5 — 2026-10-26

- **Host ports to machines.** An administrator sets a host's port pool: “Hosts” → “Port pool”. There is no pool by default.
  - A machine's owner takes a host port from the pool to the machine, TCP or UDP. A token needs the “ports” action and stays within a new “pool ports” limit (empty — none).
  - The machine's address is pinned with a DHCP reservation, the rule is DNAT on the host.
  - Token network isolation holds: another token's machine cannot get in through that host port. This was checked on live traffic.
- **Own Traffic Fly routes for a token.** A new “own Traffic Fly routes” action and a domain in the token's permissions.
  - The token publishes its machine by a name in that domain: HTTPS with a certificate on the gateway.
  - A new “routes” limit; a taken name is refused. With a DNS plugin connected, the record is set automatically.
  - The token neither sees nor edits the whole Fly map and can remove only its own route.
- Deleting a machine releases its ports and token routes.
- **MCP:** `vm_ports`, `vm_port_open`, `vm_port_close`, `fly_own_routes`, `fly_own_add`, `fly_own_remove`.
- The token permissions window now shows the “own Kubernetes cluster” action: it was added on the server in 1.17.2 but was missing from the window.

## v1.17.4 — 2026-10-26

- **A machine's full lifecycle through the hub** — for an administrator and for a token “by permission” with the “machines” action (its own machines only, within its limits):
  - **reboot;**
  - **snapshots:** take, revert, delete. For a token — a new “snapshots per machine” limit: empty means no snapshots;
  - **resources:** vCPU, memory and disk. The disk only grows; vCPU and memory apply after shutdown and start;
  - **reinstall** from an image: a new disk and first-boot settings, with the same name, network and size;
  - **full deletion:** disks, the host-list record and the token's usage.
- **Own user-data** at creation and reinstall: a `#cloud-config` with packages, files and commands (up to 64 KB). nkt sets the account, keys and login — those keys are not allowed in own user-data.
- **Where:** the API `/hub/hosts/{id}/vm/…`, the MCP tools `vm_snapshot`, `vm_resize`, `vm_reinstall`, `vm_delete`, and the script commands `vm reboot|delete|snapshot|revert|resize`.
- **Fixed:** a token can no longer create or reinstall a machine from a file on the host's disk (`host:…`) — other machines' disks live there too.

## v1.17.3 — 2026-10-26

- **A token's machines get their own network.** The hub creates a machine of a token “by permission” in that token's NAT network on the host (`nkt-t<number>`, one network per token); the token cannot set a network or a bridge.
  - **What is closed.** From such a network the host is reachable only for DNS and DHCP (and ping). The host's LAN, other token and libvirt networks, the metadata address and IPv6 are not. Only replies come in from outside. Internet access works.
  - **How it holds.** The rules live in a separate nftables table `nkt_isolation` and are set before the machine first starts; if `nft` is missing, the host installs the `nftables` package itself. If the rules are not set, the machine does not start. nkt re-checks the table at start and every 10 minutes, so it comes back after a host reboot or `nft flush ruleset`.
  - Token machines created earlier stay in their old network: re-create them to isolate them.

## v1.17.2 — 2026-10-26

- **Token machines are isolated.** A token creates a machine only on hosts within its limits (otherwise 403), a token by permission does not see other machines, and its own machines stay reachable for a token limited by hosts.
- **A script run by a token gets the same checks as the API.** Each line needs its action; machines — limits and usage, k8s manifests — the token's namespaces and quota; a deleted or expired token stops its job.
- **New token action “own Kubernetes cluster”** — for `k8s … create` and `destroy` in a script.
- The token preset “Machines: up to 3” (renamed).

## v1.17.1 — 2026-10-26

- **Your own plugin.** A plugin that is not in the catalog the administrator uploads: Plugins → Catalog → Upload your own plugin.
  - **What to upload:** an archive of the plugin folder (`.tar.gz` or `.zip`).
  - **What the hub checks:** paths and sizes in the archive; the same static `lint` as the catalog; a name not taken by the catalog; a version above the uploaded one. The hub never runs the plugin.
  - **Before saving** the window shows the whole code (a new version — a diff with the previous one); saving needs Code reviewed ticked. The audit entry carries the SHA-256.
  - **After that** the plugin, marked “own”, is installed and updated on hosts like catalog plugins. A 10-version code history is kept, and the plugins go into the hub export.
- **The `url-check` example of your own plugin** — address checks: response code, time, certificate expiry, findings, the `urlcheck ADDRESS` script command. The archive is the Download the example link in the upload window. Written by the guide for agents; the guide section walks through it.

## v1.17.0 — 2026-10-26

- **A guide for AI agents on writing a plugin** — `examples/AGENTS.en.md` in the repository and the “Writing a plugin” page on the site (ru/en): when a connector profile is enough and when a plugin is needed; the folder; the protocol and manifest; secrets; required security rules; the test against a fake; a checklist before committing.
- **The `examples/_template` template** — a working plugin with a test: copy the folder and swap the API for yours.
- **`nkt-catalog lint`** checks a plugin before the catalog:
  - the folder and `nkt-plugin.json`, matching versions;
  - dangerous code: `shell=True`, `os.system`, `eval`, a command string;
  - the live plugin without settings: the manifest in both languages with the same check the hub runs when connecting; requests without a signature or with an old timestamp get 401; an unknown op is refused; the secret never reaches the log.

  CI takes only plugins that pass both `lint` and their test into the catalog. Every plugin used to get the “tests passed” mark, Technitium included, which had no test; now it has one.
- **A Forgejo plugin** (and Gitea, catalog), written by the guide from the template:
  - a summary with findings: failed Actions runs, unsynced mirrors, many admins;
  - repositories: create, archive, sync a mirror, delete;
  - Actions runs and webhooks, including a pipeline deploy webhook;
  - users;
  - a runner registration token — once to the window or straight into a pipeline `.env`;
  - `forgejo …` commands and MCP tools.

## v1.16.6 — 2026-10-26

- Plugin guides and screenshots from the catalog are served more strictly. The README goes as plain text, an image only as a real PNG. The response forbids the browser to run anything, even when opened directly (gosec #349).

## v1.16.5 — 2026-10-26

- The Catalog window: while there is no catalog copy yet, a download error no longer says “the previous copy is in use”. HTTP 404 gets an explanation: the catalog is not published on the site yet, and an archive can be uploaded without internet.
- The CI catalog build says in the error annotation which key it found in the secret instead of the needed one — without the key's contents.

## v1.16.4 — 2026-10-26

- The plugin catalog build reads the private key from the CI secret even when it was pasted as a single line or without the `BEGIN`/`END` lines. If the secret holds the wrong key, the error now names the cause: the public key instead of the private one, a password-protected key, an OpenSSH key. The key's contents never reach the message.
- A catalog error no longer stops the site publish: the site goes out, and the catalog only when signed and checked against the key built into nkt.

## v1.16.3 — 2026-10-26

- **A Home Assistant plugin (catalog).** Home Assistant appears in Hosts as one device: an address and a long-lived token, with no add-ons on the HA side.
  - **Inventory:** version, areas, integrations, automations, device and entity counts.
  - **Findings:** entities unavailable for over 30 minutes, batteries below 20 %, available core, OS, add-on and firmware updates, no backup for over 7 days.
  - **Configuration with a diff:** which entities and integrations exist, without states.
  - **Actions:** restart, install an update, a script, an automation.
  - **Commands** — calling an HA service, such as `light.turn_off {"entity_id": "light.hall"}`, from hub scripts and MCP too.

## v1.16.2 — 2026-10-26

- **The connector plugin 1.1.0 (catalog):**
  - **More OpenWrt.** Wi-Fi: networks, encryption, clients with signal strength. DHCP static leases, firewall zones, port forwards, packages with updates (`opkg`, on OpenWrt 24+ — `apk`), temperature.
  - **OpenWrt findings:** the wan zone accepts everything; SSH or the web UI open from the internet; an open network, WEP, WPA1 or mixed mode, TKIP, WPS; port forwards; `/overlay` full; a release older than 23.05.
  - **OpenWrt actions:** restart a service, upgrade a package in the background, back up the settings on the router.
  - **Wi-Fi, WireGuard and other secrets in the OpenWrt configuration are now `***`.** `uci export` used to reach the hub's configuration history whole. Versions saved before the update still contain the keys — remove the device and add it again, and its history goes with it.
  - **UPSes:** over SNMP (APC, Eaton, CyberPower network cards — UPS-MIB and APC PowerNet) and through a NUT server. Power state, charge, runtime, load, voltage, self-test. Findings: on battery, low battery, battery replacement needed, overload, failed self-test, temperature. Through NUT — a quick self-test.
  - **IP cameras and NVRs over ONVIF:** model and firmware, RTSP streams, clock drift, Hikvision and Dahua NVR disks, reboot. The password goes as a digest, never in clear text.
- The connector Profiles screenshots moved into the plugin's folder and show the new types.

## v1.16.1 — 2026-10-26

- A plugin can set its device type's icon (an `icon` field in the manifest). The icon is one of those the hub knows, and an unknown one becomes the generic device icon. UPS, camera and Home Assistant icons are added for the new catalog types. Further device types no longer need an nkt release just for an icon.

## v1.16.0 — 2026-10-26

- **A plugin catalog.** Plugins and pipeline examples are no longer built into nkt. They live in the repository's `examples/`, and CI builds a signed catalog from them and publishes it next to the site. A new plugin or a fix to an old one reaches the hub without an nkt release.
  - About → Plugins → **Catalog**: the plugin's version, a “tests against fakes passed” mark, where it is installed and whether a newer one exists, the guide and screenshots, Install on a host.
  - The hub checks the catalog's signature (the public key is built into nkt) and every file's SHA-256. A catalog with a bad signature is rejected, and the previous copy stays in use.
  - The hub keeps its own copy, refreshed every 6 hours or with Update the catalog. Without internet — Upload an archive (`catalog.tar.gz` from the site).
  - A plugin that needs a newer nkt is not installed, with an explanation.
  - Your own catalog source (a fork or your own server) and your own public keys — in the Catalog source window with a diff and a history. These settings go into the hub export.
- Deployments → New pipeline → Examples takes the examples from the catalog, in the same order.
- Plugins already installed keep working. Update on the host takes the new version from the catalog.
- Until the catalog is published on the site (the first publish follows pushing these changes), the hub says “the catalog is not loaded yet”.

## v1.15.7 — 2026-10-26

- **Devices in the host list show their reachability and findings again.** The hub polled the device, but the agent host poll cleared its row from the shared cache every minute. In the list the device was left with “?” instead of the reachability icon and “no data” instead of findings.
- **A device icon by its type:** MikroTik, OpenWrt, macOS, Keenetic, Windows, Yandex Cloud, printer, switch. Linux without an agent gets its distribution's icon. The tooltip shows the model and version from the device itself. The icon used to be picked by a word from the device's answer (such as “RouterOS”), was not found, and a penguin was drawn instead.
- Removing a file in snapshot (fixtures) mode checks the path the same way as on a real host: only an absolute path without “..” (CodeQL #348).

## v1.15.6 — 2026-10-26

- **The Windows and connector plugins connect over SSH where they used to fail with “No user exists for uid …”.** The plugin service runs as a systemd dynamic user, and without the `systemd` NSS module (the `libnss-systemd` package) `ssh` cannot find its own user. In that case the hub now creates a permanent system user `nktp-<name>` for the plugin — no login, no home — and removes it together with the plugin. An installed plugin switches to it on “Update on the host”.
- **No more “Settings” on plugins without settings of their own** (Windows, MikroTik, connector): the hub keeps their device logins, and the window used to open empty, with just “Check”. If such a window still opens for a third-party plugin, it explains this instead of showing an empty form.

## v1.15.5 — 2026-10-26

- **A hub plugin installs and uninstalls on a host where the agent runs as a service.** “Install on a host” used to fail with “mkdir /opt/nkt-plugins/…: read-only file system”, and removal with “rm: … Read-only file system”: the nkt service sandbox closes `/opt`. The plugin directory is now created and removed outside the sandbox, the way files already were written. If the removal still fails, the message names the directory and says that the service and settings are already gone.
- **Windows and connector plugins:** the user name goes to `ssh` as a separate argument. A name with a space works, and a name or address starting with “-” is rejected and cannot become an `ssh` option. The port in the address is checked.
- **Windows:** a hint on the User field — the local name from `whoami`. For a Microsoft account it is also the local name, not the email, with the account password, not the PIN.
- **Plugin hosts guide:** a Windows section — signing in with a Microsoft account and with a key (`administrators_authorized_keys` and `icacls`), the firewall on a “Public” network, and where to install the plugin when Windows is a virtual machine. For macvtap that is the hub or another host on the network, not the KVM host: it cannot reach its own VM.

## v1.15.4 — 2026-10-26

- The secret scan (gitleaks) no longer flags a private key in the `connector` plugin test. The key was never real — just an OpenSSH header with no body — but the string matched the pattern. The test now builds the PEM label from parts, and the fingerprint of the already pushed commit is listed in `.gitleaksignore`.

## v1.15.3 — 2026-10-26

- A **Windows** plugin: servers and workstations as nkt hosts via the
  built-in **OpenSSH Server and PowerShell** — no WinRM and no agent. Add a
  device → “Windows” → address, user, password or key.
- **Inventory:** OS and build, programs, updates (KB), ports and their
  processes, administrators, roles. **Metrics** — into Monitoring.
- **Findings:** updates pending, a reboot needed, Defender or its
  signatures, the firewall off, RDP without NLA, SMBv1, Guest, BitLocker,
  a full drive, log errors over a day.
- **Configuration with a diff** (firewall rules, service start types,
  administrators), **actions** (reboot, services, background update
  installation, winget), **PowerShell commands** — in the window, scripts
  (`on win1 run "…"`) and MCP.

## v1.15.2 — 2026-10-26

- A **Yandex Cloud** plugin: VMs (start, stop, restart, boot disk
  snapshot), disks and snapshots, security groups (rules open to the whole
  internet), Object Storage buckets (public or not, size), Cloud DNS
  (zones, records and the hub's DNS functions — Traffic Fly, sites,
  autonames), Managed PostgreSQL and MySQL, balance; `yc …` commands, MCP.
- **A VM as an nkt host**: Add a device → “Yandex Cloud VM”. Findings:
  port 22, 3389 or a database open to the whole internet, a public address
  without security groups, no snapshot in 7 days, the VM is stopped or
  preemptible; the VM configuration — in versions with a diff (metadata
  values aren't stored).
- Login — a service account key; the plugin signs the JWT itself with
  `openssl` and exchanges it for an IAM token.

## v1.15.1 — 2026-10-26

- The **connector** plugin: devices without the nkt agent **by profiles**,
  no code of your own. Built-in: **macOS**, **FreeBSD**, **OpenWrt** and
  **agentless Linux** (over SSH), **Keenetic** (its HTTP API), a
  **printer** and a **switch** (SNMP). Each profile is a type in Add a
  device: inventory, metrics, findings (toner below 10 %, FileVault off,
  vulnerable packages, a reboot needed…), configuration with a diff (`uci
  export`, Keenetic running-config, rc.conf), actions and commands.
- Your own profiles — the plugin's Profiles section: New profile based on
  a built-in one and JSON editing with a diff and history. The format —
  the “Plugin hosts” guide.
- SSH: the host key is remembered on Check and verified; the password is
  not on the command line. Plugin services got their own data directory
  (`/var/lib/nkt-plugin-NAME`) — for already installed ones after Update.

## v1.15.0 — 2026-10-26

- **Plugin hosts**: devices without the nkt agent in the common host
  list. Hosts → Add a device → type → address, login, password → Check.
  The hub keeps the logins encrypted; the password is never shown nor
  logged; the device certificate fingerprint is remembered and verified.
- The device panel: **inventory**, **metrics** (every minute — into
  Monitoring), **findings** with a fix hint (critical ones — into alerts),
  **configuration with a diff** — the hub reads it hourly, so whatever
  changed on the device is visible; **actions** and **commands** in the
  device's language — with a confirmation and a dry run.
- The first plugin — **MikroTik (RouterOS 7)**: interfaces, service
  ports, neighbors, routes, firewall, DHCP; findings — updates, telnet and
  services open to all, `admin`, no input drop; reboot, update, firmware,
  backup; `/export` with versions.
- Scripts: `on HOST run "COMMAND"` (or a block up to `end`) — Check and
  the dry run are done by the plugin. MCP: `device_snapshot`,
  `device_findings`, `device_config`, `device_action`, `device_exec`.
- The hub export carries plugin hosts with their logins (re-encrypted
  with the new hub's key).

## v1.14.9 — 2026-10-26

- The **LiteLLM** example: `cert: auto` on the site and a commented
  variant through **Traffic Fly** (the certificate on the gateway, the A
  record to the gateway through the hub's DNS plugin) — both in the
  example file and in the Examples window. The README explains that
  `stream: true` is set by the client and that the gateway waits up to 5
  minutes for an ordinary answer to start.
- The Traffic Fly variant in the Examples window has a `dns: plugin` line.
- The “MCP for AI agents” guide is checked against the code by a test: a
  new tool without a line in the guide won't pass the build.

## v1.14.8 — 2026-10-25

- **For agents** on a plugin page: all its MCP tools exactly as an agent
  sees them (description, arguments, required ones, who can use them, what
  deletes, what returns a secret only into a pipeline `.env`), the script
  commands with examples and **Download JSON** in the `tools/list`
  format. A warning if MCP is off.

## v1.14.7 — 2026-10-25

- The **hub export** also carries what appeared recently: the Monitoring
  thresholds and the plugin Settings history (without secrets). Plugins,
  DNS records through plugins and experimental features were carried
  before — now the docs say so. The export guard test also sees new hub
  settings, so the export no longer falls behind unnoticed.

## v1.14.6 — 2026-10-25

- Internal: removed useless assignments in plugin script command handling
  (a CodeQL finding); behaviour is unchanged.

## v1.14.5 — 2026-10-25

- A **LiteLLM** example: one OpenAI-compatible address in front of your
  own and cloud models with virtual keys — each with its models, budget,
  limits, expiry and spend; PostgreSQL, an HTTPS site, the hub creates
  the keys.
- A **LiteLLM plugin** (Install on a host): models (with the provider key
  in a masked field), keys — create, block, delete, spend, `llm …`
  commands, MCP tools. A new key is shown **once** in the window with
  Copy, or goes **straight into the app pipeline's `.env`** — then no one
  sees it, and that's the only way for scripts and agents.
- Plugin protocol: a “show once” secret (`reveal`) and “put into a
  pipeline `.env`” (`store`) — the hub checks rights before calling the
  plugin and never writes the values to logs.

## v1.14.4 — 2026-10-25

- **Plugin Settings** for plugins installed on a host: the token,
  address, zones and the rest change without reinstalling. The hub reads
  ordinary values from the host and never shows secrets — only “set” and
  a Replace field. Check shows a diff, Save restarts the service as a
  job; if the plugin doesn't answer with the new settings, the previous
  ones come back by themselves. A version history without secrets, with
  restore. A DNS plugin reconciles the hub's records right after a
  change. A new plugin version with a new required field gets a “needs
  settings” mark.

## v1.14.3 — 2026-10-25

- A **docker-mailserver mail** example: SMTP, IMAP, Rspamd (spam and
  DKIM), fail2ban; the first `postmaster` mailbox comes from the
  pipeline's `.env`, the certificate from the host's Certificates, mail
  ports are public. The README lists what to do before deploying:
  outbound 25 at the hosting provider, PTR.
- A **mail plugin** (Install on a host — on the mail host, needs Docker):
  domains, mailboxes (add, change password, delete), aliases, the DKIM
  key, `mail …` commands, MCP tools. The password is entered in a masked
  field and appears neither in command arguments nor in the action log.
- **DNS records from a plugin**: a domain's DNS records → Set through
  the DNS plugin — MX, SPF, DKIM, DMARC go to the connected Technitium or
  Cloudflare; Check shows what changes, Apply sets it. Other values at
  the same names aren't touched.
- The hub's action log no longer stores password and token values from
  plugin operations — `***` instead.

## v1.14.2 — 2026-10-25

- The **Cloudflare DNS** plugin: zones of your Cloudflare account from the
  hub — records as a table and the whole zone as text with a diff (TTL
  `auto`, the `proxied` flag), delegation, `cf …` commands, MCP tools,
  records for Traffic Fly, sites and host autonames. Installed with
  “Install on a host” on the hub machine or any host with internet (or by
  a pipeline); the token — the “Edit zone DNS” template on the needed
  zones only.

## v1.14.1 — 2026-10-25

- Plugins: several instances of one plugin (a name in the install window,
  the hub picks a free port); a “newer version available” mark and Update
  all after a hub update; a hub in Docker no longer tries to install a
  plugin as a service on its own machine; a warning before installing a
  plugin with Docker access; a repeated script word of a second instance
  is a warning, not a refusal. The Plugins guide: where to put them.

## v1.14.0 — 2026-10-25

A new minor release: everything that went into 1.13.101–1.13.108 in one
list.

- **External plugins** (About → Plugins): a protocol for your own plugins
  in any language, a Plugins section in the menu, script commands, MCP
  tools, “plugin NAME” token rights; connecting from a pipeline or
  installing on a host without Docker.
- **The Technitium DNS plugin**: zones of several domains, records as a
  table and as text with a diff, delegation, DNSSEC; for a server that
  already runs — with an API token, no move; moving into the nkt stack —
  by its backup.
- **DNS for the hub through a plugin**: Traffic Fly route names (with
  Failover), pipeline site domains (`site.dns`), host autonames.
- **MCP**: an agent creates, edits and removes pipelines; a “create
  pipelines” token action — its own pipelines.
- A **Forgejo Actions runner** example with Docker-in-Docker.

## v1.13.108 — 2026-10-25

- Plugins: “Install on a host (no Docker)” — a plugin from the hub's
  built-in catalog (Technitium DNS for now) is installed as a systemd
  service on the chosen host by a job: the hub's version of the plugin
  file, settings in a root-only file, a separate user, 127.0.0.1 only;
  secrets stay out of the job parameters; no python3 — the package is
  installed; the plugin connects by itself; Update on the host and Remove
  from the host.
- Technitium DNS: a plugin for a server that already runs (native or your
  own compose) without moving it — signing in with a Technitium API token
  (`DNS_API_TOKEN`), no admin password needed.
- Pipeline description: an empty value in `env:` (`ZONES:`) no longer
  turns into `"@secret"` and breaks the YAML — the line stays as it is.

## v1.13.107 — 2026-10-25

- Technitium DNS: moving from a server that already runs (a native install
  or your own compose) into the nkt stack on the same host —
  `IMPORT_BACKUP`: `dns-init` restores the old console's backup onto the
  empty server (zones, records, TSIG keys, apps, DNS settings; accounts —
  with `IMPORT_AUTH`). TSIG keys already on the server aren't overwritten
  (`TSIG_OVERWRITE` — replace). Steps, move and rollback scripts — the
  example's README, §9.
- Plan: post-quantum migration (PQC) and lighter OS work — TODO.md.

## v1.13.106 — 2026-10-24

- The DNS plugin sets records for the hub: names of Traffic Fly routes
  with the “DNS through the plugin” box — at the gateway address on Apply
  (one name on several gateways — Failover), domains of pipeline sites
  with `site.dns: auto` (or addresses) — before the certificate, host
  autonames `<host>.<zone>` (About → Plugins). The hub remembers what it
  set and doesn't touch other records; “Check” shows the difference, a
  check runs every 10 minutes. In a script — `fly route … dns plugin`, in
  a pipeline — `dns: plugin` in the `fly:` block.

## v1.13.105 — 2026-10-24

- The Technitium DNS plugin (the “Technitium DNS Server” example, the
  `plugin` service): zones of several domains right in the hub — add one
  with a site or mail template, records as a table and the whole zone as
  text with a diff and history, a registrar delegation check (NS, glue,
  what public resolvers see), DNSSEC and DS records; `dns …` commands in
  scripts, `dns_*` MCP tools. The secondary server gets new zones by
  itself — through a catalog zone (RFC 9432). The “Plugin: Technitium
  DNS” guide.

## v1.13.104 — 2026-10-24

- External plugins: “About” → “Plugins”. A plugin is a separate program (a
  container deployed by a pipeline), the hub reaches it over SSH with a
  signature; connecting from a pipeline (host, port and secret taken from
  it) with a preview of what the plugin adds. A plugin adds a section to
  the Plugins menu (tables, forms, editing documents with a diff and a
  version history), script commands (`plugin NAME WORD …`), MCP tools and
  the “plugin NAME” token-by-permission action. The protocol and a
  plugin example — the Plugins guide.

## v1.13.103 — 2026-10-24

- MCP: creating pipelines — `list_pipeline_examples` (ready descriptions
  from the examples), `get_pipeline`, `dry_run_pipeline` with a
  description text, `create_pipeline`, `update_pipeline` (the diff in the
  answer), `remove_pipeline` (with the stack, as a job); the same calls in
  the API.
- Token by permission: a “create pipelines” action — compose only on the
  token's hosts; pipelines it created are its own: it can deploy, edit and
  remove them, not others'. The “Agent: compose with limits” preset
  includes it.

## v1.13.102 — 2026-10-24

- MCP guide: an example of a token by permission — which tools the agent
  sees and which errors it gets (over a limit, privileged, actions per
  hour); a `tools/list` check and the token window's MCP examples;
  actions without a person — with an admin token or one by permission,
  the assistant's script — via Run.

## v1.13.101 — 2026-10-24

- A “Forgejo Actions runner” pipeline example: your own runner for
  building images, Docker-in-Docker (a separate dockerd), registration
  with a token from `.env`, a daily cache cleanup; workflows that build an
  app image and deploy it by webhook or registry polling, and that build
  the nkt hub image (examples/forgejo-runner, the CI/CD examples guide).

## v1.13.100 — 2026-10-24

- **Traffic Fly on hosts with old nftables** (Debian 11, Ubuntu 22.04
  and others, before 1.0.6) no longer fails with `syntax error,
  unexpected '}'` in `nkt-fly1.nft`: a chain was named `mss`, which is an
  nftables word. The chains are renamed on the host and the gateway; the
  files are checked with nftables 0.9.8, 1.0.2 and 1.0.6. Update nkt on
  the host and press “Apply”.
- **The route identifier fills in by itself:** from the first name, the
  label or the kind with the port; invalid characters are fixed as you
  type, the hint under the field says what's allowed, and next to a
  disabled “Save” — what's missing.
- **`fly:` in a pipeline:** a bad `route` gives an error with the rule
  and a ready variant, `*.` with a certificate on the gateway — a clear
  error.

## v1.13.99 — 2026-10-24

- **chi 5.5.0.** The HTTP router library is updated: an advisory about
  client address spoofing in `ClientIPFromXFF`. nkt doesn't use that
  function (the address for tokens comes from the connection itself); the
  update is so as not to keep a vulnerable version.

## v1.13.98 — 2026-10-24

- **A token “by permission”.** A third API token role: read plus only the
  chosen actions — deploy, “Start” / “Stop”, scripts, k8s manifests,
  machines, containers, services, Traffic Fly, moves, fail2ban,
  vulnerabilities; pipelines, scripts and clusters by name; presets for
  common cases.
- **Resource limits as sums.** CPU, memory and disk — total and per host,
  over everything the token deployed and created. A compose service
  without `limits` gets the token's limit, above the limit — refused;
  what reaches outside the stack is forbidden (`privileged`, host
  network, host paths, the docker socket); free space is checked before a
  deployment. Machines — a count and the limits of one, only its own. k8s
  — only its own namespaces, the hub puts a `ResourceQuota` and a
  `LimitRange` there. Actions per hour — a limit too.
- **The ledger in the token window:** “In use … of …”, the entries and
  “Release”; things removed outside nkt drop off on a check.
- **MCP** shows a token only its allowed tools; new `create_vm` and
  `vm_power`. The token window has **MCP examples**, with the issued
  secret — right after creation.

## v1.13.97 — 2026-10-23

- **The assistant is a chat.** Questions on the right, answers on the
  left, each with its time; the feed takes the full height, the input
  sits at the bottom; what the assistant looked at — a “looked at: N ▾”
  line. “Clear the conversation” — with a confirmation.
- **“Dry run” and “Run” — in a job window:** hosts and steps, the
  script's questions, progress and log. A successful “Run” closes the
  window by itself, the message keeps the outcome with a link to the log;
  on failure the window stays with the error. The same in finding
  analysis.
- **Names as links with a menu.** Hosts, containers, services, pipelines,
  scripts, clusters, routes and groups in messages: open in the section,
  ask the assistant, restart, deploy, start or stop — for an admin and
  with a confirmation.
- **Favorites on the right:** a star on a question, sections, dragging,
  deleting; a click sends the question. Kept on the hub for each user.
- **Hints while typing:** “host”, “container”, “service”, “pipeline”… and
  “@” open a list; hosts have “all hosts”, containers and services come
  from the named host.
- **DeepSeek in thinking mode** no longer fails on the second turn:
  `reasoning_content` goes back to the provider as it requires.
- **The hub export** carries assistant favorites (with user accounts),
  the deployments' “stopped” tag, the edited monitoring instruction and
  the “Check tools” result; a test keeps new settings from dropping out
  of the export.

## v1.13.96 — 2026-10-23

- **`docker stack PATH start|stop` in scripts.** `start` brings up what is
  already on the host without going to the registry: a stopped container
  with a private image comes up without a key. `stop` stops it without
  removing anything. Neither takes a block.
- **“Check” hints about pipeline stacks.** `docker stack` on a stack
  deployed by a pipeline is a yellow warning (it doesn't stop saving or
  running): such a stack is better started and stopped with
  `deploy PIPELINE start|stop`.
- **A clear `unauthorized`.** If `docker stack … up` failed at the registry
  without a key, the error says how to bring the stack up:
  `deploy PIPELINE start` or `docker stack PATH start`.
- **The assistant and finding analysis** bring a stopped stack back with
  `start`, not `up`; a script with `up` on a pipeline's stack goes back to
  the model to be fixed; they don't offer on their own to start a stopped
  deployment.

## v1.13.95 — 2026-10-23

- **“Stop” and “Start” a deployment.** For a compose pipeline that has
  been deployed: stopping is `compose stop` on all its hosts (containers,
  volumes and `.env` stay), with two confirmations — what it affects
  (hosts, Traffic Fly routes) and that the service becomes unavailable.
  Starting brings up the same version: an image missing on the host is
  pulled with the pipeline's registry key — where `docker stack … up` from
  a script failed with `unauthorized`.
- **A “stopped” tag** on the pipeline row (who, when); alerts for a stopped
  deployment's Traffic Fly targets come marked; a new deployment clears
  the tag by itself.
- **Wherever deployments are:** in a script — `deploy PIPELINE stop|start`
  (a dry run shows what it affects), over the API —
  `POST /api/hub/pipelines/{id}/stop|start`, in MCP — `pipeline_power`, in
  n8n — **Pipeline → Start / Stop**.

## v1.13.94 — 2026-10-23

- **The profile editor — as for scripts.** The editing window has
  **“Check”** (parsing with the same code as saving: an error with a line
  or what the profile sets), **“Save”** only after a successful check,
  **“Ready-made profiles ▾”** (a base server, nginx, a Docker host with a
  stack) and a **“?”** that opens the profile format.
- **“Profile format” on the docs site.** A new page with every profile
  section, examples and ready-made profiles — built from nkt code, a test
  keeps it from falling behind. The profile card has “Text” and
  “Reference” tabs: the site page, without access to the site — the help
  built into nkt.
- The example on the “Profiles” page had wrong `firewall` and `files`:
  the old example would not save.

## v1.13.93 — 2026-10-23

- **“?” leads to its own tab's help.** By the “Scripts” title — the
  “Scripts” page, by “Services” — “Service descriptions” (both used to
  lead to “Profiles”). The “Deployments” tabs (“Pipelines”, “Sites”,
  “nkt-edge”) have their own “?” next to the name.
- **The profile format reference is on the profile and in the editing
  window,** not a second “?” by the section title.
- **“Script commands” starts with an overview:** every command by group,
  each with a link to its section and what it does.

## v1.13.92 — 2026-10-23

- **A draft from a model answer — without browser storage.** “Open as a
  script” passes the script text and the question to the model in the
  tab's memory, not through sessionStorage.

## v1.13.91 — 2026-10-23

- **Assistant: an answer instead of “tools unsupported”.** If the
  provider rejects the request with tools — at once or on the request
  with their results, as OpenAI-compatible servers sometimes do — the
  assistant answers from a hub snapshot, and next to the “from a
  snapshot” tag is what the provider said. If the snapshot fails too,
  the error names both reasons.
- **“Check tools” checks the second step too:** it sends the model the
  probe tool's result, as the assistant does, and on a refusal shows the
  provider's answer.

## v1.13.90 — 2026-10-23

- **Version history — as in the other editors.** For scripts, profiles
  and service descriptions “History” is a table: No., time, author,
  note, size, a “current” label. Each revision has **“Content”** (the
  whole text), **“Difference”** with the current or the previous one,
  and **“Back to the editor”**: the text goes into the editing window
  and is written only by an ordinary save with a diff.

## v1.13.89 — 2026-10-23

- **“Script commands” on the docs site.** A new page with every command
  of the script language: syntax, arguments, an example for each, and
  ready-made scripts. It is built from the same command descriptions in
  code that “Check”, the reference and AI work from — a test keeps it
  from falling behind the code.
- **“?” in the editor and on the script.** An icon in the title of the
  editor window and the script card opens that page.
- **The “Reference” tab — from the site.** By default it shows the same
  site page; the “Site / From nkt” switch gives the built-in help when
  the site isn't reachable (its ready-made scripts still go into the
  editor). The choice is remembered.

## v1.13.88 — 2026-10-23

- **A script from an answer runs right in the window.** Under a script
  that passed “Check”, in an assistant answer and a finding analysis, an
  admin gets **“Dry run”** and **“Run”**. The script is saved by itself (a
  Latin name, a note on the source, an “AI” tag); “Run”, after a
  confirmation, starts one job: a dry run, and if it passes — the run; a
  failed dry run doesn't touch the hosts. Progress and the outcome are
  right there, without going to “Scripts”; **“Ask the assistant about the
  result”** hands it the outcome and the log. The API and MCP run with
  `"dry_first": true`.

## v1.13.87 — 2026-10-23

- **`docker stack … up` without a block.** The line
  `on HOST docker stack PATH up` with no content starts the file already
  on the host — a block (YAML up to `end`) is needed only to write the
  file; `down` takes no block. The parser used to require `end`, and
  script lines under the command ended up in the compose file. “Check”
  now catches a block closed in the wrong place (“`end` is misplaced:
  lines N–M are script commands”) and compose that isn't YAML.
- **“Check” is in the script editor window**, the result under the text;
  “Save” is available once there is a name and the text passed the check.
- **Scripts from AI are checked right away.** A script in an assistant
  answer or a finding analysis passes “Check” on the hub; on errors the
  model fixes it once, the result is under the block. “Open as a script”
  gives a Latin name (`ai-…`, `fix-…`), a note saying where it came from
  and an already checked text; the list shows an “AI” tag. A downloaded
  script's file name is in Latin letters.

## v1.13.86 — 2026-10-22

- **Local models in two clicks.** The “Model analysis” card has ready
  address buttons for the “OpenAI-compatible” provider: Ollama, LM Studio,
  llama.cpp, vLLM, OpenRouter (local ones get a 300 s wait and no aliases
  right away — the data goes nowhere). The **“Check tools”** button shows
  whether the model can call tools: this decides whether the assistant
  looks at the hub's data itself or answers from a snapshot. The result is
  also shown on the assistant page. Docs: “Local and other models” and
  “MCP with a local model”.
- “Experimental features” now say “on / off”.

## v1.13.85 — 2026-10-22

- **Assistant and MCP moved to “Experimental features”.** “About” has two
  new checkboxes: “Hub assistant” (the menu item) and “MCP for AI agents”.
  Both are **off by default** and turn off for real: when off they answer
  403 with a hint where to turn them on. Turning MCP on, the window warns
  that an agent with an admin token acts without confirmation. If you
  already connected an agent over MCP — tick the box.
- A pool server's weight in descriptions is parsed as an integer with no
  type conversion (CodeQL).

## v1.13.84 — 2026-10-22

- HTTP sources of service descriptions reach this host only
  (`localhost`, 127.0.0.0/8, `::1`): the request address is rebuilt from
  checked parts. The internal network is no longer allowed — an API in a
  container is polled through a port published on 127.0.0.1.
- Port and weight in descriptions are parsed as integers without overflow
  (CodeQL findings).

## v1.13.83 — 2026-10-22

- **Your own services, secured.** Description command sources now run as
  the nobody user — even a wrong command changes nothing on the host; as
  root only with an explicit `as_root: true` (the built-in RabbitMQ
  description has it), and the hub marks such descriptions (“commands as
  root”) and writes them to the audit log. HTTP sources reach only this
  host and the internal network, with no redirects. Password and token
  files can't be in closed paths, and a symlink to a closed file isn't
  read.
- CodeQL and gosec findings fixed: the HTTP source address check, an
  explicit file name check when writing descriptions, number bounds, the
  rescan context.

## v1.13.82 — 2026-10-22

- **Docs with examples for everything new.** “Your own services” → “More
  examples”: Tomcat (xml), Kafka (properties), MySQL (ini), the RabbitMQ
  API with a password from a file, Consul (a command), memcached (regex) —
  each checked by a test on the same files. Examples were also added for AI
  in the script editor, the fix script in finding analysis, the assistant
  (a sample conversation, a comparison with MCP) and MCP (a job with
  waiting, an agent at work); the API reference lists MCP, the assistant,
  service descriptions, `nkt services` and `nkt mcp`.
- Service descriptions: `each` may end with transforms —
  `"$.listeners | split(,)"` iterates the parts of a line (Kafka: several
  addresses in one).

## v1.13.81 — 2026-10-22

- The “Your own services” docs are rewritten: a step-by-step “your own
  service in 5 minutes” (the description, `nkt services test`, a rescan),
  quotes in YAML, when changes are picked up, source limits, who owns a
  file with several descriptions, a full Traefik example; a link from
  “Services”.

## v1.13.80 — 2026-10-22

- **Service descriptions on the hub.** “Profiles” has a new “Services”
  tab: your own descriptions with edit history and diffs, built-in ones to
  view and override. The editor has “Check”, “Parse log” (the draft is
  parsed on a chosen host) and “Path builder”: a file, API answer or
  command output sample from a host as a tree, a path by click, the result
  at once. “Deliver to hosts” sends the descriptions as a job. On a host,
  `/etc/netknownsthat/services.d` files are a separate “Configs” category
  with history. Descriptions are part of the hub export.

## v1.13.79 — 2026-10-22

- **Built-in parsers go through descriptions.** nginx, HAProxy, Caddy,
  Docker, Podman, LXD, libvirt, Kubernetes, the firewall and fail2ban
  now have descriptions too (`engine:`): a file in
  `/etc/netknownsthat/services.d` turns off a parser you don't need, points
  nginx at a non-standard main file, sets other compose files or the
  libvirt URI — without editing the service's environment. `nkt services`
  lists them too. Parsing didn't change: the test host snapshot before and
  after matches byte for byte.

## v1.13.78 — 2026-10-22

- **Ready service descriptions:** Traefik, RabbitMQ, Redis, PostgreSQL,
  Mosquitto and Envoy now show on the resource map — addresses, TLS,
  pools and backends, versions — and get checked: an unprotected Traefik
  dashboard, RabbitMQ guest over the network, Redis without a password on
  all addresses, trust in pg_hba.conf, anonymous Mosquitto login, Envoy
  admin exposed and more. Their files are in “Configs”, their units in
  “Services” with control buttons. Any built-in description can be
  overridden with your own or turned off. Docs: “Your own services” →
  “Built-in descriptions”.

## v1.13.77 — 2026-10-22

- **Your own services: YAML descriptions.** Any program — Traefik,
  RabbitMQ, Tomcat, your own service — can be described in
  `/etc/netknownsthat/services.d/*.yaml`: how to find it, where to read
  from (a file, the HTTP API, a read-only command), in which format (yaml,
  json, toml, ini, env, properties, “key value”, xml, regex) and what to
  take with JSONPath paths. The service shows up on the resource map, in
  findings (your own rules) and in “Configs”. A broken description doesn't
  break the scan — the last good version keeps working. `nkt services` —
  what is found, `nkt services test file.yaml` — a step-by-step parse log.
  Docs: “Your own services”.

## v1.13.76 — 2026-10-22

- **Hub assistant.** A new “Assistant” menu section: ask about the fleet
  — “which critical findings and where to start”, “why did the job fail” —
  and the model looks at hosts, findings, services, alerts, jobs,
  pipelines, moves and Traffic Fly itself (read only, with your rights)
  and answers; above the answer you see what it looked at. Changes come
  as a script: it passes “Check” right away, “Open as a script” takes it
  to the editor, you run it. A model without tool calling answers from a
  hub snapshot. Docs: “Hub assistant”.
- MCP: the hub machine (`host_id: -1`) works in host tools; the answer
  language is the `X-NKT-Lang` header (the `nkt mcp` bridge sets it from
  the locale).

## v1.13.75 — 2026-10-22

- **MCP for AI agents.** The hub is an MCP server: Claude Code, Claude
  Desktop and Cursor connect to `https://hub/api/mcp` with an API token and
  see nkt as tools — hosts, findings, services, containers, alerts,
  pipelines, scripts, stack moves, Traffic Fly, clusters. The rights are
  the token's: a read token only looks, an admin token runs actions right
  away, without confirmation (all of it in the audit log as
  `token:<name>`). With `"wait": true` a tool waits for the job and
  returns the outcome with the log. For clients that start a server as a
  command there is the `nkt mcp` bridge (address and token from the
  environment). Docs: “MCP for AI agents”.

## v1.13.74 — 2026-10-22

- **A fix script with a finding analysis.** When the fix can be done with
  nkt script commands (packages, services, firewall, files, certificates),
  the model adds a script block for this host, with **"Open as a script"**
  under it: a new script in "Profiles" → "Scripts" with that text. Checking,
  the dry run and running are up to a person.

## v1.13.73 — 2026-10-22

- **"AI ▾" in the script editor:** explain the selection (or the whole
  text), write commands from `# AI: …` lines, write a script from a task
  description. The model gets the language reference and the names of
  hosts, groups, profiles, pipelines, clusters and gateways (no addresses or
  secrets). The answer goes through "Check" right away, errors go back to the
  model for another attempt; into the editor only through a diff window, and
  a person runs the script.

## v1.13.72 — 2026-10-21

- **API tokens get scripts, moves, Traffic Fly and clusters.**
  - Scripts: list, text, check and **running a saved** script
    (`POST /api/hub/scripts/{id}/run` with answers and `dry_run`); a token
    cannot create or edit scripts.
  - Moves: plan, stack move, rollback, "remove old", progress and record.
  - Traffic Fly: map, status, history, saving the map, point operations,
    switching, applying — only for a token without a host limit (the map is
    shared).
  - Clusters: list and nodes, saved manifests, `kubectl diff` and
    `kubectl apply` per cluster. Creating and deleting clusters, the
    kubeconfig and Helm stay closed.
  - A token limited by hosts: a script only if entirely on its hosts
    (checked before the run), a move only between them, only clusters with
    all nodes on them.
- **n8n:** **Script → Run**, **Migration → Preview / Move Stack**,
  **Traffic Fly → Apply / Get Map / Get Status**, **Cluster → Apply Manifest
  / Diff Manifest**.
- Docs: "Hub API" — the permissions table, limits, `curl` examples; n8n;
  "Through the API and n8n" sections in "Scripts", "Moving a stack with
  Traffic Fly" and "Cluster: from zero to the first pod".

## v1.13.71 — 2026-10-21

- **Scripts: "Ready-made scripts ▾" right in the editor window** — an example
  is inserted whole (with a question if the text already has your edits).
  Before, the ready-made scripts were only on the page's "Reference" tab,
  under the editor window.
- Docs: the path to scripts is "Profiles" → the "Scripts" tab → "New script" →
  "Ready-made scripts ▾" (in "Moving a stack with Traffic Fly", "Cluster: from
  zero to the first pod" and "Scripts").

## v1.13.70 — 2026-10-21

- Parsing `fly route` in scripts: the "the key has a value" check sits right
  at the access (CodeQL #325 "Off-by-one comparison against length"); there
  was no out-of-bounds access; a test for keys without a value at the end of
  the line.

## v1.13.69 — 2026-10-21

- **Documentation site: vite 6.4.4** instead of 5.4.21 inside vitepress 1.6.4
  (`overrides` in `site/package.json`) — closes the `launch-editor` and
  esbuild alerts (Dependabot #22–#24). They concerned only the site's
  development server; the published site and nkt were not affected.

## v1.13.68 — 2026-10-21

- **Scripts: cluster and Traffic Fly.** New commands:
  - `k8s CLUSTER ingress cilium [port N]` — Cilium Ingress in host network
    mode (a port on every node) as a job on the control plane, the Cilium
    version stays the same;
  - `k8s CLUSTER apply … end` — a manifest to the cluster (in a dry run —
    `kubectl diff`);
  - `k8s CLUSTER wait deployment NAME` — wait for the replicas;
  - `fly route …` — a Traffic Fly route, applied; `targets cluster CLUSTER
    port N` — targets on all cluster nodes; `fly apply` — apply the map.
- **A ready-made script "A Kubernetes cluster: from zero to the first pod"** —
  the "Reference" tab of "Scripts" and `examples/scripts/k8s-first-pod.nkt`;
  the guide of the same name has a "The same as a script" section.
- The host gets `POST /api/k8s/cilium/ingress` (a port; fixed commands).

## v1.13.67 — 2026-10-21

- **Scripts: deployments and moves.** New commands:
  - `pipeline NAME … end` — save a pipeline as in the pipeline window (`env:`
    values go to secrets, `generate:` is created by the hub, another value for
    an already set key is an error, not a silent replacement);
  - `deploy PIPELINE` — deploy and wait for the result (in a dry run — the
    pipeline's dry run);
  - `migrate HOST CONTAINER to HOST [switch-fly] [switch-pipeline]
    [clean-leftovers]` — move a stack as from the hosts map: a plan with
    obstacles before the stack stops, rollback on error;
  - `wait url URL [CODE]` — check an outside address with a request from the
    hub (DNS, gateway, certificate as for a user).
- **A ready-made script "Forgejo behind Traffic Fly: deploy and move"** — the
  "Reference" tab of "Scripts" and `examples/scripts/forgejo-fly.nkt`; the
  "Moving a stack with Traffic Fly" guide has a "The same as a script" section.
- "Check" no longer complains about host names from parameters (`on ${HOST}`)
  — they are checked at run time; the "Scheme" shows a "Hub" block with
  pipelines, deployments and outside checks.

## v1.13.66 — 2026-10-21

- **Guide "A Kubernetes cluster: from zero to the first pod"** — step by
  step: kubeadm with three machines on two hosts over WireGuard, Cilium
  replacing kube-proxy, dry run and creation, Cilium Ingress in host network
  mode (port 8080 on every node), a `whoami` test pod and outside access over
  `https://` through a Traffic Fly route to all three nodes — certificate on
  the gateway, balancing, a failed node taken out; cleanup and common
  problems.

## v1.13.65 — 2026-10-21

- **Guide "Moving a stack with Traffic Fly"** — step by step with Forgejo:
  preparation, the plan window, the move steps on the map, checks (web and
  `git` over HTTPS and SSH), rollback, removing the old copy, common
  problems.
- **Forgejo through Traffic Fly** — `examples/forgejo/pipeline.fly.yaml`:
  web (`https`, certificate on the gateway) and git over SSH (`tcp` 2222)
  through the gateway, nothing opened on the host; such a stack moves
  between hosts without DNS changes.
- **Hosts map:** stacks moving onto a collapsed host (more than 12 tiles) no
  longer hide under "+N more" — ghosts come first. The move plan window no
  longer carries the outdated "switch Traffic Fly after the move" hint — the
  checkboxes above switch the routes and the pipeline.

## v1.13.64 — 2026-10-21

- **Go 1.26.10** (was 1.26.9): a `crypto/x509` fix — distrust compromised
  intermediate certificates (GO-2026-6809). It affects TLS verification,
  including outside port checks.
- **vite 8.3.4** for building the UI (was 8.3.0): closes the `launch-editor`
  alerts (development server only, never part of the nkt build).

## v1.13.63 — 2026-10-20

- **Narrow window and phone: secondary controls go into "☰".** The
  buttons, switches and checkboxes above the hosts list, on the hosts map,
  in the fail2ban and "Monitoring" headers and in the Traffic Fly card no
  longer spill over two or three rows: whatever does not fit in one row
  goes into "☰", the main ones stay outside. Checkboxes work right in the
  menu, a dot on "☰" means a hidden filter is on. The map legend is one
  "Legend (N)" button. A pipeline row keeps "Deploy" and "⋯".
- **Card headers:** when the buttons on the right do not fit they move
  under the title instead of squeezing it into a word-per-line column
  (Traffic Fly's "Map and apply", the "Configs" editor).

## v1.13.62 — 2026-10-20

- **Traffic Fly on Ubuntu 26.04: the host tunnel did not come up** —
  "sysctl: permission denied on key net.ipv4.ip_forward", "nft -f
  /etc/wireguard/….nft: Permission denied". The "wg-quick" AppArmor
  profile runs `sysctl` and `nft` in narrow sub-profiles: `nft` cannot read
  files and `sysctl` cannot turn on forwarding. Forwarding and the `nft`
  rules are now set by the `nkt-fly-rules@<tunnel>` service right after
  `wg-quick@<tunnel>` (and after a reboot), and forwarding stays on
  through `/etc/sysctl.d/90-nkt-fly.conf`; the PostUp keeps only what the
  profile allows. The same on the gateway, where forwarding was silently
  not turned on. Update nkt on the hosts, "Reinstall" the gateway and
  "Apply" — the keys stay the same. The hub recognizes this error from
  older versions and says what to do.

## v1.13.61 — 2026-10-20

- **A container move is shown live on the hosts map.** A ghost tile on
  the new host with data running to it and a percentage; for Traffic Fly
  routes a line to the new target is drawn, waits for the gateway check
  and takes the traffic while the old one fades; the pipeline and its
  site switch the same way, with a "site …: setting up / ready" label.
  Moves started elsewhere are shown too. The "Refreshing the map…" veil no
  longer covers the map — it is a label in the corner. With "reduce
  motion" on in the system there is no movement.
- **The map in one column** with up to five hosts: narrower and larger.
  "Columns: auto / 1 / 2" to choose yourself.

## v1.13.60 — 2026-10-20

- **Garage deployment example — your own S3 storage.** "Deployments" →
  "New pipeline" → "Examples" → "Garage (S3 storage)": a single node, the
  config from a template in the repository with secrets from `.env`, the
  bucket and access key created by the one-shot `garage-init` through the
  admin API, the S3 API through an HTTPS site with no file size limit, the
  garage-webui admin panel on `127.0.0.1:3909` only. Web access to files for
  clients (Filestash) is commented out; how to enable it is in the
  example's README.
- **Request body limit for a site.** `max_body` in a pipeline's `site:`,
  "Request body limit" in the site window: empty means 64m as before; `0`
  means no limit and no buffering at nginx (uploads are streamed); otherwise
  a number with k, m, g. Kept in the hub export.
- **`generate:hex12`** — 24 hex characters (a Garage key is `GK` + this value).
- **`nkt health` verifies HTTPS against nkt's certificate** instead of
  skipping the check: it trusts only the certificate from `NKT_TLS_CERT` (or
  `<data>/tls/cert.pem`). Resolves the CodeQL alert "Disabled TLS
  certificate check".

## v1.13.59 — 2026-10-20

- **Traffic Fly is its own menu section** (it was a Deployments tab): map,
  routes, gateways, history, apply.
- **Deleting a container removes it from routes.** In the host's
  "Containers", if the container is a Traffic Fly target, a "remove the
  target" checkbox (on). Deleted bypassing the hub — "no such container on
  the host" and "remove the target" in the route window.
- **Rolling a move back without the new host.** The new host does not
  answer — "Roll back without the new host": the old stack starts, routes
  and the pipeline switch back; once the host is back — "Stop the second
  copy".
- **Deleting a host takes along what refers to it:** sites, the host in
  pipeline descriptions, Traffic Fly targets, move records (checkboxes,
  on). A site of a host deleted earlier — "host deleted" and "Forget".
- **"Use the hub package cache"** in "About" — off by default (on if the
  cache is already in use); switching runs a job that removes or restores
  the apt proxy on the hosts.
- **The background operations button stands out** — accent colour; a job
  that failed while you were elsewhere turns it red for a minute.
- **Hub and nkt image health check — `nkt health`:** understands HTTPS too
  (`NKT_TLS_ENABLED`), a hub deployment with TLS no longer fails the health
  check (in the image from the next release).
- "Edit" in "Experimental features" instead of `common.edit`; a test
  checks that UI keys exist in both dictionaries.

## v1.13.58 — 2026-10-20

- **The Traffic Fly gateway comes up on Ubuntu 26.04.** AppArmor there
  keeps `wg` from reading a key outside `/etc/wireguard` ("fopen:
  Permission denied" even for root). WireGuard keys and rule files now
  live in `/etc/wireguard/` on the gateway and hosts — keys move, they do
  not change. Update the gateway ("Reinstall") and nkt on the hosts, then
  "Apply".
- **The WireGuard failure reason is in the message:** `wg-quick` log lines
  and a hint — AppArmor, a kernel without WireGuard (a container VPS), a
  taken port.
- **WireGuard checked up front:** the gateway installation probes the VPS
  kernel with a test interface, the Traffic Fly dry run probes the hosts.
- **Gateway installation is visible:** "checking the host…" in the window,
  the job log, an "installing…" row and the outcome in "Gateways"; adding
  an edge by hand shows "connecting…". Job windows open on a hub without
  a built-in local host too.
- **"Experimental features" in "About":** "Hosts map" and "Kubernetes
  clusters" are hidden by default; the checkboxes only hide the interface,
  the features keep working (existing clusters keep them shown).
- nkt-edge guide: roles and requirements as a table, a "Traffic Fly
  gateway" section, WireGuard troubleshooting.

## v1.13.57 — 2026-10-19

- **"Test nkt hub" example** — a second hub in Docker on this hub's
  machine (`localhost`): the image of the same version, its own ports
  `127.0.0.1:18443` and `18446`, the admin password created by the hub
  ("Secrets" → ".env"). The README covers logging in, updating, and why
  not to import the production hosts into it.
- **"Another hub" on a host.** A hub passes the host its identifier (not
  carried by an export), the host remembers hubs for 15 minutes — if a
  second hub talks to the host, it gets an orange icon in "Hosts". The
  import plan reminds in the "Hosts" section that the hosts stay under the
  source hub too.
- **A hub in a container does not deploy or move its own stack** — a
  refusal with an explanation instead of a job that would stop the hub.
- Guide: if `docker pull` of the hub image answers "denied", the package
  is still private on GitHub — how to open it.

## v1.13.56 — 2026-10-19

- **Moving a pipeline's stack** (Forgejo, n8n, WordPress or any other
  deployed by a pipeline): the move window recognises the pipeline's
  stack and, with a checkbox (on), switches the pipeline to the new host —
  the host in the description (a new version), the deployment record and
  the site (proxy and certificate on the new host, removed from the old
  one). "Roll back" switches the pipeline back too. Without switching
  there is a red warning: the next deployment would bring the stack up on
  the old host.
- **Many routes on a map tile** — two circles and "+N" (red and blinking
  if a hidden one has a failing target); the full list is in the tooltip.
  Before, the marks ran over the container's name.

## v1.13.55 — 2026-10-19

- **The map after a move — no stale data.** A host refreshes its
  container list right after every move step (stop, unpack, rollback,
  "Remove old") — before, the old host showed a stopped container as
  running for up to five minutes. The map waits until the containers
  appear on the new host and stop on the old one.
- **The old copy is visible at once:** grey and dashed, it does not drag
  and does not open the host's section (a click opens "Roll back / Remove
  old"). The map recognises it by the latest move record, not by state.
- **Traffic Fly marks on the old copy** are grey and do not blink: a
  reserve stopped on purpose; only targets that failed unexpectedly blink.
- **While the map re-reads after a move,** it cannot be rearranged: the
  overlay catches clicks and drags, the move buttons are disabled.

## v1.13.54 — 2026-10-19

- **"Technitium DNS Server" example** — your own name server: a primary
  and a secondary on different hosts (zone transfer with a TSIG key,
  changes arrive in ~10 s), DNS-01 validation for Let's Encrypt
  certificates through cert-manager (RFC 2136; the key can change only TXT
  and only in the validation subzone), failover records (live addresses
  only), DoH behind the site proxy, DoT with a certbot hook. Initial setup
  is a one-shot service through the API on every deployment; recursion for
  private networks only (not an open resolver). In the "Examples" menu the
  selected host's address for port 53 is filled in. Tested on docker:
  updates with and without the key, transfer and NOTIFY, Failover on both
  servers, DoH, DoT with certificate reload.

## v1.13.53 — 2026-10-19

- **TUI: you can see work in progress.** While a long action runs (saving
  a config with validation, rollback, rescan), a spinner with seconds
  turns on the status line.
- **TUI: windows fit the terminal.** The editor, history and forms shrink
  to the window size — the border, fields and hints stay visible even at
  80×24.
- **TUI: edit history in one window.** `v` in "Configs" or `F2` right in
  the editor: `Enter` shows the diff with the current file, `r` rolls back
  to a version (just write it, or write and reload the service). The
  editor has a hint line and "● modified" while edits are unsaved.
- **Guide: removal.** "Host installation" gets a "Removal" section (from
  the hub and by hand in one block), "Hub installation" covers removal for
  each option (systemd, from source, Docker, Kubernetes); the hub and nkt
  on the hosts are removed separately.

## v1.13.52 — 2026-10-19

- **"Apply immediately" on the map — no window.** Drop a tile on another
  host and the hub checks the plan quietly; with no obstacles or warnings
  it moves right away (Traffic Fly routes switched, the old copy's
  leftovers removed) and opens the job log. An obstacle or a warning opens
  the plan window as before.
- **New alerts:** nkt-edge out of touch with the hub for over two minutes
  and back online; a deployment site's certificate expiring — once a day
  the hub checks the sites from outside and alerts 14, 7 and 3 days ahead
  and when it has expired; "deployment failed" now also goes to the
  journal ("succeeded" is optional and not recorded by default).
- **"Old stack after a move"** is now in the journal settings and in the
  event choice of bots and webhooks — it was missing, and a bot with
  selected kinds never got this reminder.
- **Telegram and Slack bots and outgoing webhooks** get the same kinds as
  the journal (forecast, UPS, Traffic Fly, moves, deployments, nkt-edge,
  certificates); hub events in the journal get a button to the right
  "Deployments" tab.

## v1.13.51 — 2026-10-19

- **The map shows the result after a move.** While the map re-reads the
  hosts after a move it is covered with "Refreshing the map after the
  move…"; the hub drops both hosts' cached lists at the end of the job (and
  a stale answer requested during the move can no longer overwrite the
  fresh one), and if the moved container is not visible on the new host
  yet, the map re-reads once more.
- **Hub export and import — Traffic Fly, deployments, moves.** The file
  now carries the Traffic Fly routes with their history and the tunnel
  address and port allocation, where each pipeline's stack is deployed
  (plus old stacks not yet removed), and the container move records. Host
  and nkt-edge numbers differ on another hub — the import remaps them by
  name and address; whatever is missing is skipped and listed in the
  report. Routes appear one by one in the import plan with "skip /
  replace". After the import press "Apply" in Traffic Fly.
- **Hub installation in one block.** In the "Hub installation" guide the
  binary, the `SHA256SUMS` check, the unit, `hub.env` and the start are a
  single command block; the machine's architecture is detected
  automatically (in the host and nkt-edge installation too). `nano`
  instead of `$EDITOR`.

## v1.13.50 — 2026-10-19

- **A stack on the map is one block.** Containers of one compose project
  sit together in a shared frame labelled "stack <name>". While you drag any
  of them, all the stack's tiles are highlighted and the cursor reads
  "stack <name> · containers: N": the whole stack moves.
- **External networks on a move.** The move window lists the stack's
  external networks; one missing on the new host is an obstacle (before,
  the stack failed to start). If the network has other containers, a
  warning says they will not reach the stack after the move. "Remove old"
  removes the project's networks too.
- **"+N more" on a collapsed host** shows how many hidden containers are
  planned or being moved.

## v1.13.49 — 2026-10-19

- **Moving back works.** After moving a stack to another host and removing
  the old one, moving it back used to hit "already there" (the old copy's
  stack directory and volumes stayed). Now the move window shows the old
  copy's leftovers and removes them itself (a checkbox, on), then moves the
  current data.
- **"Remove old" with data also removes the stack's directories**, not just
  containers and volumes; without the checkbox there is a warning that the
  leftovers will block moving back.
- **A moved container can be dragged again.** A running container is no
  longer mistaken for the "old copy" (that made the whole map pan when
  grabbing it); in move mode the old copy opens its menu instead of panning.

## v1.13.48 — 2026-10-19

- **A container move switches Traffic Fly keeping the role.** If the
  container was an active route target, it becomes active on the new host
  (the new target goes in as a reserve, is swapped in after its check, the
  old one goes to reserve); a reserve stays a reserve. A checkbox in the move
  window, on by default; "Roll back" and "Remove old" fix the routes too.
- **The map redraws itself after a move.** A spinner on the moving tile and
  on the new host; when it ends the hosts are re-read bypassing the cache and
  the links are rebuilt.
- **A plan of moves or "Apply immediately"** — as in Traffic Fly: moves pile
  up and go with "Apply moves (N)", or start right away.

## v1.13.47 — 2026-10-19

- **Moving a container to (or from) the hub machine no longer hangs.** The
  hub's migration job and the host steps shared one queue, and on the hub
  machine the job manager is shared — the job waited for its own step. Now
  they use different queues.
- **Cancelling a move rolls it back.** Cancelling in Jobs also cancels the
  step on the host: packing starts the containers again by itself; after
  the stop, what was created on the new host is removed and the stack on
  the old host starts.
- **A stalled transfer is cut off.** 10 minutes without data between hosts
  ends the transfer with a clear reason and a rollback instead of waiting
  forever.

## v1.13.46 — 2026-10-19

- **Security policy.** The repository has `.github/SECURITY.md`:
  vulnerabilities are reported privately via "Report a vulnerability" on
  the GitHub Security tab; acknowledgement within 7 days, assessment and
  plan within 30, a GitHub Security Advisory after the fix. Linked from
  the README.

## v1.13.45 — 2026-10-19

- **Container moves: stricter checks on transfer file paths.** A transfer
  file on the host is only opened and written inside the transfers
  directory — after CodeQL findings.

## v1.13.44 — 2026-10-19

- **Moving a Docker container to another host — by dragging on the hosts
  map.** A Move button above the map; drag a Docker tile onto another
  host's block; the plan window shows what moves (the whole compose
  project or a standalone container), volume and directory data with
  sizes, images, ports and what is in the way. The stack on the old host
  stops, data and images stream through the hub, the stack starts on the
  new host; an error rolls back by itself. The old one stays stopped: the
  map offers "Roll back" and "Remove old", and after a week there is an
  alert. Both hosts need this nkt version; deployment pipeline stacks come
  next.

## v1.13.43 — 2026-10-19

- **Traffic Fly: active targets on top, switching by drag.** On the map
  and in route details active targets come first with reserves below.
  While editing the map, drop a reserve onto an active target of the same
  route (or the other way round) and those two trade places; the rest of
  the pool stays as is. The spot is highlighted green or red; only a
  target that passes its check goes into service, and only after the
  "Switch traffic from A to B?" question.

## v1.13.42 — 2026-10-18

- **Hosts map: wheel zoom works.** The wheel handler was attached before
  the map window existed, so zoom only worked with the buttons.
- **Hosts map as PNG.** The PNG button downloads the whole map as an image
  (with the current filters, at twice the screen density), the date and
  legend on top; in privacy mode host names, IPs and domains are replaced
  by `•••`.
- "Running only" also hides offline hosts; a route's gateway address is
  blurred in privacy mode.

## v1.13.41 — 2026-10-18

- **Hosts map.** In Hosts, on the right of the button row, a Map switch
  (off by default): each host's containers, VMs and LXD as tiles (type,
  state, image or OS, IP, ports, CPUs and memory), and on the left the
  Traffic Fly routes and deployment pipelines with links to their tiles,
  each in its own colour; a reserve target is dashed, a failing one
  blinks. Hover or click highlights the links; the wheel zooms at the
  cursor, dragging pans, buttons −, +, Fit; a host with more than 12 tiles
  shows "+N more" and "Expand all"; search and filters. Clicking a tile
  opens the host's "Containers and VMs" section.
- **Traffic Fly: the container panel lists only hosts that have some.**
  While editing the map each host shows its number of containers, VMs or
  LXD; empty and offline hosts are hidden ("hosts without targets hidden:
  N — show").

## v1.13.40 — 2026-10-18

- **The dry run no longer breaks on image checks.** The hub waited 30
  seconds for the host, while checking images in the registry
  (`docker manifest inspect`) took up to half a minute per large image such
  as `postgres:17-alpine` — the dry run failed with `context deadline
  exceeded` although the deployment worked. Now the hub waits up to 5
  minutes for a stack dry run and deployment (and logs that the host is
  checking the stack), and the host checks images with a direct manifest
  request to the registry (about a second), in parallel; private images
  still go through docker.

## v1.13.39 — 2026-10-18

- **`.env` right in the pipeline description.** An `env:` block in
  `compose:`: on save the values move into the pipeline's encrypted `.env`
  ("Secrets") and the description keeps `"@secret"` — the values are in
  neither the database, the version history nor the audit log.
  `generate:hex32`, `generate:password` and others let the hub create the
  value, once; replacing an already set value with your own asks first.
  A dry run of a draft sees the values through hub memory.
- **Container config files from the description.** A `configs:` block —
  text right in the description or a file from the repository; the host
  fills in `${NAME}` from the stack's `.env`, the file is mounted read-only
  with mode and owner; a change recreates the service. The finished file
  with secrets stays out of the config history; the dry run shows the diff
  with secrets masked.
- **Deployment examples without a trip to Secrets.** All examples' `.env`
  values are an `env:` block with `generate:`, next to a commented-out
  `ports:` (how to publish the service on another host port).

## v1.13.38 — 2026-10-18

- **`# WARNING` in the changes window is red and bold too.** In a diff an
  added or removed warning line stayed green or plain: the added-line
  color overrode the highlight.

## v1.13.37 — 2026-10-18

- **`# WARNING` lines are red and bold.** In the pipeline description and
  config editors, in diffs before saving and in version history, a line
  starting with `# WARNING` stands out — handy for flagging danger in your
  own descriptions.
- **Deployment examples warn about third-party code.** Every example (and
  the description the Examples menu inserts) starts with two `# WARNING`
  lines in Russian and English: the repository and images are third-party
  and their security and stability are not guaranteed. The READMEs carry
  the same warning.
- **New example: Authorizer + PostgreSQL.** A sign-in and user server
  (OAuth2/OIDC), version 2.4.2: our own compose file (theirs builds the
  image from source and expects variables v2 does not read), settings as
  flags from the pipeline's `.env`, the site through the proxy and a
  commented-out Traffic Fly variant.
- **httpbin uses the `cyd01/httpbin` image.** The example pipeline
  overrides the image to `cyd01/httpbin:latest` (amd64 only; for arm64
  remove the `images:` block).

## v1.13.36 — 2026-10-18

- **“Hide sensitive data” covers the newer sections too.** Privacy mode now
  blurs Deployments: site domains and hosts, nkt-edge (addresses,
  fingerprint), Traffic Fly — the map (gateways, route names, target
  hosts), tables, client addresses, edit fields and the container panel.
  Also diffs before saving, error messages, sudo rules and user, the nkt
  user list, fail2ban addresses, the container user and VM network
  addresses. The map shows no full-name tooltips in this mode.

## v1.13.35 — 2026-10-18

- **Hardening after scanner findings.** Unpacking the embedded UI for a
  browser without gzip is size-capped; the compressed binary copy in the
  hub cache no longer loses a disk write error; the build script reads
  each file once.

## v1.13.34 — 2026-10-18

- **Traffic Fly: dragging targets on the map works.** Pressing a target
  used to start selecting captions and the browser broke off the drag; on
  phones scrolling took the gesture. Targets now drag with a mouse or a
  finger (in editing mode the map does not scroll by touch).
- **A clear draft discard.** A “Discard draft (N)” button and a “Discard
  map changes?” window with “Discard” and “Keep editing” instead of
  “Cancel” / “Discard”.

## v1.13.33 — 2026-10-18

- **Traffic Fly: mouse-driven map editing.** An “Edit map” button
  replaces “Redirect”. A container from the panel dropped onto a route or
  one of its targets joins the pool **as a reserve** (checked, no
  traffic); clicking a target opens a menu: “Switch traffic here” (only
  when the target passes its check, after a short confirmation),
  “Activate”, “To reserve”, “Edit” (port, weight), “Move to another
  route”, “Remove from pool”. Drag a target onto another route or into the
  trash below the map; the mouse wheel over a target changes its weight.
  Reserves are drawn dashed.
- **Draft or immediately.** By default actions pile up on the map with
  marks (“+ new”, “→ reserve”, removed ones struck through) and go out
  with “Apply changes (N)” — one revision and one job. The “Apply
  immediately” switch sends each action to the queue as a job. While a job
  runs, the affected targets show a countdown spinner.
- **Guards.** The route's last active target cannot be moved to reserve,
  moved away or removed; only a reserve can be removed; traffic switches
  only to a live target. Replacing a target by dropping a container onto
  it is gone: add it as a reserve first, then switch.

## v1.13.32 — 2026-10-18

- **Packages: if the hub cache cannot fetch it, install directly.** When
  the hub package cache answers with an error (say `502` for a hosting
  provider's internal mirror the hub cannot see), any package installation
  nkt does on a host (Traffic Fly, nkt-edge, preparation, UPS, profiles,
  UI buttons, system updates) is retried bypassing the cache, with a log
  line about it. Such installations used to fail.
- **Traffic Fly: a tidier map.** Columns of equal width (targets are not
  stretched), and in Redirect mode candidates are drawn as the same blocks
  as targets — border and dot by state, address and ports — as a fourth
  column on the right.

## v1.13.31 — 2026-10-18

- **Host updates use a third of the traffic.** The hub sends the nkt
  binary (and nkt-edge) compressed: about 11 MB instead of 30. The host
  unpacks it and checks it against the hub's binary by SHA-256; without
  `gzip` on the host it goes as before. The compressed copy is made once
  and kept in the hub cache.
- **The binary is 2.3 MB smaller** (29.7 → 27.4 MB): the web UI is stored
  compressed inside it and sent to the browser as is, so pages load faster.

## v1.13.30 — 2026-10-18

- **Traffic Fly: redirect by drag and drop.** A Redirect button on the map
  and a Containers and VMs panel: a container onto a target replaces it,
  onto a route adds it to the pool; clicking a target opens a menu
  (“Redirect to…”, “Remove from pool”). The window shows a diff and a
  choice: **smoothly** (default: the new target after checks, the previous
  one drained and removed once its connections finish; if the new one is
  not alive, the previous stays) or **at once**; “Save and switch” runs a
  job with a log.
- **A simpler map:** gateway → route → target, the host before the target
  name, long names shortened in the middle, tunnel state on the target.
- A pipeline with `fly:` also waits for drained targets' connections to
  finish before removing them.

## v1.13.29 — 2026-10-18

- **Traffic Fly: per-client limits.** A route has “connections per
  address, at most” and “new per second per address, at most”; the gateway
  drops the excess (the kernel for routes by port, the router for routes by
  name), editable in the route editor, and `max_conns:`/`rate:` in
  pipelines.
- **A host accepts from the tunnel only route service ports**, replies and
  ICMP, so a compromised gateway cannot reach the host's other services or
  container networks.
- **MSS in the tunnel** is clamped to its MTU, so large packets do not
  stall where ICMP is filtered.
- The guide has a “Performance and security” section with measurements
  and the commands to repeat them.

## v1.13.28 — 2026-10-18

- **Traffic Fly: access from allowed addresses only.** A route can list
  client addresses and networks; the gateway cuts everyone else itself
  (the kernel for routes by port, the router for routes by name), and the
  route window shows how many were denied. Let's Encrypt checks always
  pass. In pipelines — `allow:` in a `fly:` block. Handy for VM consoles,
  service ports and admin panels.

## v1.13.27 — 2026-10-18

- **Traffic Fly in pipelines.** A `fly:` block in a compose pipeline
  description: after a successful deployment the route's targets become the
  service containers on the deployment hosts. No route — it is created; the
  same targets — nothing is pushed, only checked (targets alive,
  certificate valid); targets changed — new ones are added, previous ones
  drained and removed once the new ones pass checks. The pipeline never
  overwrites an existing route's kind, names or certificate — it only
  warns. Dry run shows what will happen.
- **Port ranges** for coturn relay ports and the like: ports are kept end
  to end, one target serves (the first live one).
- **Apply without changes pushes nothing**: a node with the same
  configuration is skipped, certificates read “valid until …, not
  reissued”.
- “Not applied” no longer lingers after Apply; site names in Routes are
  links opening a new tab; target drain is labelled clearly (“no new
  connections”) with a hint.
- The guide has examples: a site with a gateway certificate, MQTT, STUN,
  coturn and a pipeline with `fly:`.

## v1.13.26 — 2026-10-18

- **Traffic Fly: gateway certificate checks before applying.** When a
  route has a gateway certificate, Dry run and Apply refuse a gateway
  older than 1.13.25 (an old gateway used to skip the box silently) and
  check from outside that the name's DNS points to the gateway and its
  port 80 answers, with a clear warning in the job log instead of a vague
  Let's Encrypt error. The gateway reports its version, shown in Gateways.

## v1.13.25 — 2026-10-18

- **Traffic Fly: the gateway certificate was not issued** (“no viable
  challenge type found”). The gateway requested the certificate right
  after Apply, but the issuing library offers the port 80 check only once
  its port 80 handler exists, and it was created lazily, so Let's Encrypt
  was offered nothing. The handler is now created when the service starts,
  and the gateway also supports the port 443 check (TLS-ALPN-01). After
  updating the gateway (Reinstall) the certificate is requested by itself.

## v1.13.24 — 2026-10-17

- **Traffic Fly: the redirect to https goes only to the gateway's own
  name.** The redirect address on the gateway's port 80 comes from the
  gateway configuration rather than the request's `Host` header; a request
  with a foreign name gets 421. Names and errors in the certificate log
  carry no line breaks.

## v1.13.23 — 2026-10-17

- **Traffic Fly: a certificate on the gateway.** An HTTPS by name route
  has a “Certificate on the gateway (Let's Encrypt)” box: the gateway
  obtains and renews the certificate itself (checked over its port 80),
  terminates TLS and sends the target plain HTTP with the client address in
  `X-Forwarded-For` and `X-Real-IP`; `http://` redirects to `https://`. A
  container serving HTTP no longer gives `ERR_SSL_PROTOCOL_ERROR`. The
  route window shows the certificate's expiry or why it was not issued.
- **Traffic Fly is sturdier without the hub.** Every 30 seconds a host
  compares container, VM and LXD target addresses itself and rewrites the
  rule if a container was recreated with another IP; the gateway and hosts
  check the WireGuard interface key on their own timer. On a gateway with
  INPUT DROP the WireGuard port is opened when the tunnel comes up, and a
  gateway without iptables but with an nftables drop policy shows a
  warning in Gateways. The guide has a “Without the hub” section.
- **nkt-edge is its own Deployments tab**, before Traffic Fly.

## v1.13.22 — 2026-10-17

- **Traffic Fly: the tunnel did not come up after a second Apply.** The
  WireGuard private key is set when the interface comes up rather than
  kept in its config file; a repeated Apply updated the interface with
  `wg syncconf`, which makes it match the file exactly — and wiped the
  key. The gateway (`wg show nkt-fly public-key` → `(none)`) silently
  dropped host handshakes. Now the key is set again right after
  `syncconf` on the gateway and on hosts, and on every summary the
  gateway and hosts compare the interface key with the file and restore
  a missing one themselves — just update the gateway (Reinstall) and the
  hosts.
- The “UDP blocked” hint is now “gateway rejects”: a firewall on the way,
  the gateway's own firewall, or a missing key, with a command to check.

## v1.13.21 — 2026-10-17

- **Traffic Fly: you can see why a tunnel is down and where packets get
  lost.** Under the gateway and at the host on the map, the reason comes
  from WireGuard counters on both sides: “not configured yet” (Apply did
  not reach it), “not on gateway”, “tunnel down on the host”, “UDP 51820
  blocked” (the host sends, the gateway gets nothing: provider firewall or
  outbound UDP), “key mismatch”, “link lost”, with “host sent / gateway
  got” bytes.
- **Apply checks target hosts first**: nkt is installed and at least
  1.13.12, otherwise a clear refusal before any change. Requests to a host
  have a 20-second limit and one retry; instead of “context deadline
  exceeded” you get “host … did not answer within 20 s” with what to
  check. Dry run does the same.

## v1.13.20 — 2026-10-17

- **Traffic Fly: the container and VM list in the route editor is fast.**
  For every target row the hub used to ask the host for containers, VMs
  and LXD one after another, so on a host without libvirt or LXD waiting
  for a refusal held up the whole list. Now only the chosen kind is
  fetched, in parallel with an 8-second limit, once per host for all rows,
  and the hub keeps the list for 30 seconds; while loading the field says
  “loading…”, with a refresh button (↻) next to it.

## v1.13.19 — 2026-10-17

- **Traffic Fly: “0 of N alive” when there is simply no data.** Until the
  gateway sent its summary (right after Apply, or when it missed a poll)
  and until targets were checked at least once, the table and the map
  showed “0 of N alive” in red, as if the targets were dead. Now it is “no
  data” in grey, and a target not checked yet shows “checking” in the
  route window.

## v1.13.18 — 2026-10-17

- **Traffic Fly: “WireGuard key: HTTP 404” on a gateway that is also a
  hub host.** The `nkt-fly` service took commands on `127.0.0.1:8446`,
  which nkt on the same VPS holds (Kubernetes port forwards), so the hub's
  commands went to nkt. `nkt-fly` now listens on `127.0.0.1:8447` (written
  to `edge.env`); the installation checks that the port is free and that
  `nkt-fly` does not crash, and a 404 from the gateway is explained in
  words with a hint to reinstall. For a gateway already installed, press
  “Reinstall” for it.

## v1.13.17 — 2026-10-17

- **Traffic Fly and nkt-edge: installation no longer fails over another
  package.** If the host has a half-configured package (often `grub-pc` on
  a cloud image), apt exits with an error even though the needed packages
  were installed. The hub now checks the commands themselves (`wg`,
  `wg-quick`, `nft`, `conntrack`, `certbot`): if they are there, the
  installation goes on, and the log names the broken packages and how to
  finish them (`sudo dpkg --configure -a`, for grub-pc
  `sudo dpkg-reconfigure grub-pc`).

## v1.13.16 — 2026-10-17

- **nkt-edge: “port 8444 on the host is already taken: ?” on a free
  port.** The pre-install port check treated a port as taken whenever the
  command printed anything, including the sudo warning “unable to resolve
  host …” (the VPS name missing from `/etc/hosts`). Now only real
  listening sockets on that port count.

## v1.13.15 — 2026-10-17

- **New hosts: passwords are not stored, password login is turned off.**
  - The hub no longer writes the SSH password to its database: only the
    first installation needs it, and until then it lives in the hub's
    memory. The installation switches the host to the hub key and
    **always** turns sshd password login off (checking key login and
    rolling back if the key does not get in), in both Automatic and Manual
    modes.
  - **A sudo choice** in the New host window: narrow (default) or full,
    passwordless.
  - **Password sudo**: the hub checks the sudo password before installing
    (the SSH one by default; a different one goes in its own field), uses
    it once and does not store it. If it does not work, a window asks for
    it or shows a command to grant sudo yourself. If the installation
    fails, the sudo rule goes back to what it was.
  - **A sudo password for the preparation's new user** (optional), so you
    can run sudo with a password yourself after narrowing.
  - **Manual mode**: instead of the commands you can enter the SSH
    password once — the hub places the key, checks login and starts the
    installation.

## v1.13.14 — 2026-10-17

- **Installing nkt-edge with narrow sudo.** The hub no longer refuses on a
  stale state: before refusing it checks the host's sudo again, so if full
  sudo was given back by hand, the installation goes ahead.
- Without full sudo, the install window lets you **enter the user's sudo
  password once**: the hub grants full sudo only for the installation and
  then puts the previous rule back, on success and on failure alike. The
  password lives only in the hub's memory until the job starts and reaches
  the host through stdin, never the command line.
- The same window shows a **ready command** with a Copy button to grant
  full sudo yourself; its temporary file comes from `mktemp`.

## v1.13.13 — 2026-10-17

- **Traffic Fly: stricter about file names and numbers.** WireGuard keys
  and host rules are written only under an interface name of the known
  form (`nkt-flyN`) and only inside the Traffic Fly directory — a name from
  a request or the hub config can't lead a write outside it. A gateway
  WireGuard port outside 1…65535 and a connection mark leaving its range
  are now rejected explicitly.

## v1.13.12 — 2026-10-17

- **Traffic Fly — inbound internet traffic through your own VPS.** A new
  tab, Deployments → Traffic Fly: a cheap VPS with a public address
  receives traffic and passes it over WireGuard tunnels to containers,
  virtual machines, LXD and host services behind NAT.
  - Targets see the **real client IP**: routes by port go through the
    kernel without source rewrite, routes by name pass it via PROXY
    protocol v2.
  - **TCP and UDP**; **80/443 are split by name** (SNI and `Host`, an
    exact name beats a wildcard); other ports go port-to-pool.
  - **Pools with load balancing**: least connections, round robin or
    sticky by client IP; weights, draining a target for maintenance, TCP
    or HTTP checks — a down target leaves the pool by itself.
  - **Link map** gateway → route → host → target: color is state,
    thickness is connections. Click a route for targets, traffic and
    clients; client addresses are shown to admins only and only while
    there are at most 30, everyone else sees a count.
  - Edits go through a diff window, every save is a version, history
    allows restoring; Dry run and Apply run as jobs.
  - The gateway is installed from the hub as nkt-edge with the new
    **fly** role — no name or certificate needed. The gateway and hosts
    work without the hub too: everything comes back after a reboot.
  - New alerts: “target down / back up”, “no live targets in pool”,
    “tunnel down / up” — to Telegram, Slack, webhooks, n8n and the app.

## v1.13.11 — 2026-10-14

- **UPS: connecting instead of UPSilon now works end to end.**
  - “Find UPS” sees the UPSilon `rupsd` process (only `upsilon` was looked
    for — a running UPSilon showed as stopped), its autostart (service,
    `init.d`, `rc.local`, cron), the port from its settings and USB-COM
    adapters (PL2303, CH340, FTDI, CP210x) with their port.
  - “Connect UPS” preselects the driver and port from what was found
    (`nutdrv_qx` + `/dev/ttyUSB0`); the port field no longer disappears
    silently — for `usbhid-ups` it is disabled with an explanation.
  - The job stops `rupsd`, disables the UPSilon autostart, tries driver and
    port variants, logs the driver's answer, doesn't hang on starting
    services; if none works, it puts everything back, the autostart and
    UPSilon itself included. The log no longer prints the script.

## v1.13.10 — 2026-10-14

- **UPS via NUT** — “Hardware” → “UPS”.
  - **“Find UPS”** looks for a UPS on USB and COM ports (Megatec/Cypress —
    Ippon, SVEN, Powercom and others UPSilon 2000 works with; APC, Eaton,
    CyberPower) and for UPSilon traces, changing nothing.
  - **“Connect UPS”** — as a background job: stops UPSilon, installs `nut`,
    describes the UPS, `upsd` on 127.0.0.1 only; if the UPS doesn't answer,
    everything is put back. Optionally the host shuts down on low battery.
  - State, charge, load, runtime on battery, a 24-hour chart; findings
    “power lost”, “battery low”, “no link”, “replace battery”; alert
    thresholds — with a diff and history.
  - Hub: “power lost”, “power restored”, “UPS battery low”, “no link to UPS”
    events — to the journal, Telegram, Slack and webhooks; a UPS icon in the
    host row. In the app — the UPS on the host overview.

## v1.13.9 — 2026-10-10

- Host list: the status icon in the first column is centred with equal
  space on both sides; the column is narrower, the freed space goes to the
  name.

## v1.13.8 — 2026-10-10

- The tab icon shows in Safari too: besides the SVG — `favicon.ico` (16,
  32, 48 px), a 32 px PNG and an `apple-touch-icon` for iPhone and iPad
  bookmarks. Safari, which doesn't show SVG icons, used to get none.

## v1.13.7 — 2026-10-10

- App: the “No nkt on the machine” dialog is fully translated — the English
  interface no longer shows Russian text in it (the app build in CI passes
  its tests again).

## v1.13.6 — 2026-10-10

- **A machine's screen in the app takes the whole screen.** Keys, zoom and
  the hint are in a floating menu: a round button in a corner (its colour is
  the connection state), draggable with a finger. An error shows as a strip
  at the top.
- **Zoom by orientation:** in portrait 50–150% (100% — the whole picture);
  in landscape up to 200%, 150% fits the screen width exactly. Remembered
  per machine and orientation.
- **A machine in the common host list** has a "Screen" button through its
  host, on the web and in the app; for a machine without nkt (Windows) the
  app says "no nkt on the machine" and offers the screen instead of empty
  sections.
- The OS icon of a machine without its own nkt (Windows) under "+" comes
  from its host's machine list instead of “?”.
- Host list: the OS icon no longer eats into the name — the name shows its
  full 10 characters again.

## v1.13.5 — 2026-10-10

- **An OS icon before the name** of a host, virtual machine, LXD instance
  and container — in lists, window titles, pickers and hub summaries, on the
  web and in the app. Brand icons (Ubuntu, Debian, Alpine, Windows, Fedora,
  RHEL…), the tooltip gives the full name and where it comes from: host —
  `/etc/os-release`, container — os-release of the running container, LXD —
  `image.os`, libvirt machine — the QEMU guest agent, the libosinfo tag or a
  guess from Hyper-V flags (a semi-transparent Windows icon with “?”).
- A Windows guest has no text console — “Screen” instead.
- **App: VNC/SPICE screen zoom** — “−”/“+” from 50% to 150%, “⤢” fits,
  “Move” scrolls an enlarged picture with a finger; remembered per machine.
  A Windows screen no longer runs off the edge.

## v1.13.4 — 2026-10-10

- **Deployment: `up` does not pull images a second time.** After the pull
  step with the registry keys, `up` runs with `--pull never`. Before, with
  `pull_policy: always` (including from `compose.images`), `up` went to the
  private registry again without a key and failed with `unauthorized`. If
  compose has no `up --pull`, the flag is not set and the log warns.
- **`up` failed while pulling an image** — the log names the cause and the
  real state of the stack by container IDs before and after: "the previous
  version is running", "the stack was not running before the deployment
  either", "recreated before the error" or "no containers" — instead of a
  generic "the stack did not start".

## v1.13.3 — 2026-10-09

- **Deployment: an image from `compose.images` is always pulled.** Besides
  dropping `build:`, the hub sets `pull_policy: always` for a service with
  an image from the pipeline description — before, `pull_policy: missing`
  from someone else's compose file kept the old `latest` on the host
  ("Skipped").
- **Registry key for an image from a variable.** `image: ${APP_IMAGE:-…}` is
  expanded with the pipeline `.env`, and the key from "Secrets" is picked by
  the real address — before, the hub saw only the `${…}` text and passed no
  key to the host.
- **Clear image name errors:** `http(s)://` in the address or an empty
  variable before `/` — in the description, the dry run and on the host
  before the pull, naming the service with a hint.
- **The dry run** warns: `pull_policy` other than `always` with the image
  already on the host — the old one will be deployed; `build:` from a
  directory that is not on the host; a registry key that matches no image of
  the stack. The deployment log explains "Skipped" from `compose pull`.
- **Port check (TLS to a bare address)** no longer turns off certificate
  verification by itself: if it fails, the certificate is shown with the
  reason; the service's answer needs “do not verify the certificate”.

## v1.13.2 — 2026-10-09

- Security: built with Go 1.26.9 and golang.org/x/net 0.60.0 — fixes in
  net/http, HTTP/2 and crypto/tls. The registry CA file on the host is
  named by a hash of the address rather than the address itself.

## v1.13.1 — 2026-10-09

- The pipeline's "Access" button is now **"Secrets"**, and the window has
  tabs: "Repositories", "Registries", ".env".
- **Repositories:** besides the main repository's key — keys for other
  repositories by address prefix (`github.com/vendor/`). When the
  repository has `.gitmodules`, submodules are fetched automatically, each
  with its own key (token or ssh).
- **Registries:** a list of registry keys — address, login, token and an
  own CA for registries with a self-signed certificate (Harbor and the
  like); add, edit, delete, login check. Each image of the stack is checked
  and pulled with its own registry's key — images from several private
  registries in one stack. Now with Podman too, without `podman login` on
  the host. The host puts the CA into its engine's `certs.d`; system-wide
  trust is not changed.
- An older single registry key works as before and shows as "registry not
  set" — "Edit" binds it to an address.

## v1.13.0 — 2026-10-09

- **Deployments: a site's certificate is manual by default.** A site from a
  `site:` block no longer issues its certificate itself: a ready valid Let's
  Encrypt certificate for all the names is taken, certbot is not run and the
  proxy is not stopped. With no certificate the site is not set up, with a
  hint ("issue it in “Certificates” or set `cert: auto`"); the stack is
  deployed. `cert: auto` keeps the old behaviour (certbot issues it,
  stopping the proxy for the check), `cert: /path` uses your own file (the
  key next to it or `cert_key:`). Before, every deployment could stop
  HAProxy for certbot even though the certificate was valid.
- **nkt leaves a hand-configured proxy alone.** HAProxy's own frontend on
  80/443 or the name in someone else's nginx `server` — the site gets the
  "proxy by hand" state, and later deployments only check HTTPS. The dry
  run warns in advance.
- The certbot log no longer says "certificate issued" when certbot answered
  "no action taken": "the certificate is valid — certbot did not reissue
  it".

## v1.12.0 — 2026-10-08

- **Version numbering is semver.** New features bump the second number (the
  first new feature after a release: 1.11 → 1.12), fixes bump the third.
  This version's features are in the 1.11.x sections below.

## v1.11.184 — 2026-10-08

- **Deployments: the pipeline registry key works for the deployment.** The
  "login:token" in "Access" used to serve tag watching only: the dry run
  said "could not check: unauthorized" about a private image, and the
  deployment did not pull it without `docker login` on the host. Now the dry
  run checks the image from the hub with this key, and the deployment hands
  it to the host only for the `pull` (a temporary Docker config, deleted
  right after). The key belongs to the registry in `registry:` or to the
  stack's only registry besides Docker Hub. It is not passed to podman
  (`podman login` is needed).
- **"Access" in a new pipeline's window is always active:** without a name
  the pipeline is saved under the name from `project:` or the compose link
  (taken — `-2`, `-3`).
- **`.env` is editable:** "Edit .env" opens the current text (shown after a
  confirmation and written to the audit log); before saving — the
  difference by keys: added, changed, removed, without values.

## v1.11.183 — 2026-10-08

- **"Add image…": the "Delete the archive after loading" checkbox** (on,
  active together with "Load into Docker/Podman right away"): after a
  successful `docker load` the archive is deleted from the host; if loading
  failed it stays for a retry. In the API — `remove=1` on upload and
  `"remove": true` on download by URL.
- Deployments, dry run: when "variables without a value" are really a `$`
  inside a value (a password hash `$2y$10$…`, a password with `$`), the
  check names the file and line and suggests `$$` in compose and single
  quotes in `.env`.
- Deployments, description window: a comment at the end of a line
  (`project: app # …`) no longer ends up in the stack name and other fields.

## v1.11.182 — 2026-10-08

- **Docs:** a self-signed certificate and the terminal — why the browser
  after a while stops opening the terminal, consoles and live logs, and how
  to fix it for good (the address in `NKT_TLS_HOSTS`, a trusted
  certificate); the hub's connection to a host (one shared SSH connection,
  large transfers separately, "unreachable" from the second failed poll).
- API docs: uploading Docker and Podman images to hosts (signed in as an
  administrator, and by URL with a token), jobs, whole-tab pages, `?lang=`;
  corrected: file uploads are closed to tokens.
- Docs: mobile app screenshots (Russian and English) and reshot "Hosts",
  "About", "Certificates".

## v1.11.181 — 2026-10-08

- **Mobile app (Android): a machine's screen.** "Screen" on a running
  libvirt machine (VNC or SPICE) and an LXD VM (SPICE) opens the web's own
  page full-screen, already signed in: a tap is a click, a finger is the
  mouse; at the top Esc, Tab, arrows, ⌫, ⏎, Ctrl+Alt+Del and the on-screen
  keyboard. A self-signed hub certificate is accepted only if it was pinned
  at sign-in.
- Web interface: a machine's screen as a whole page (`/screen/popout`); the
  page language can be set with `?lang=`.

## v1.11.180 — 2026-10-08

- **Mobile app: touch charts.** A finger on a chart marks a bucket and shows
  its time and every line's value; slide sideways and the mark follows; the
  readout stays until a tap outside. New charts, as in the web: a target's
  history in "Availability" (availability and latency) and a host's charts in
  the hub's "Monitoring" (CPU, memory, load, disks — from a day to a year).
- Mobile app: Enter on the terminal's key bar after the arrows; the
  interface scale can be any percent from 50 to 100.

## v1.11.179 — 2026-10-08

- The mobile app's CI build (`mobile`) is by hand only, with a choice of
  platform: `android`, `ios` or both. It used to run on every commit to the
  app and took a macOS runner each time.

## v1.11.178 — 2026-10-07

- **Mobile app on a small screen:** the interface scale in About — 80, 90
  (the default), 100 or 115 %, text and spacing together; the breadcrumbs
  became the top bar's title (one row instead of two); rows of buttons wrap
  instead of running off the edge; tabs scroll; host cards are tighter.
- Mobile app: rotating the screen no longer drops the terminal or a
  console; with a phone on its side the hub sections are a rail at the
  side, and the terminal with the keyboard up no longer shrinks the font to
  specks.

## v1.11.177 — 2026-10-07

- **Mobile app: console** of a Docker or Podman container, an LXD instance
  and a machine (serial) — the "Console" button on a running one's card in
  "Containers"; Docker and Podman let you pick the user.
- Terminal and console: `exit` in the shell closes the session cleanly —
  the app says "Session closed" rather than "Network error: EOF".
- Mobile app: when the host refuses a terminal or console, its explanation
  is shown (e.g. "the web terminal is disabled: set
  NKT_TERMINAL_ENABLED=true") instead of "Expected HTTP 101".
- iOS build: fixed the framework compile error (an `ExperimentalForeignApi`
  opt-in for scheduling the background check).

## v1.11.176 — 2026-10-07

- **Mobile app:** stopping and restarting an LXD instance and "Save" for
  Docker images run as a host job with a log, as in the web interface (they
  used to be cut off by the request limit on a machine or a big image).
- Mobile app: top bar buttons no longer disappear — a leaving page wiped
  the new page's buttons, and a page with two sets (refresh and "+") kept
  only one.

## v1.11.175 — 2026-10-07

- **Mobile app, "Availability":** targets of your own — "+" adds a ping,
  TCP, HTTP or HTTPS target (an address no host config mentions), and each
  target's menu has "check now", enabling and disabling checks, and
  deleting for your own ones.

## v1.11.174 — 2026-10-07

- **Mobile app: the background operations indicator**, as in the web
  interface — an icon in the top bar with the number of jobs running on
  the hub and on every host; a list with the step and a bar, and picking
  one opens the job's log.

## v1.11.173 — 2026-10-07

- CI, iOS app build: only arm64 is built for the simulator — the Kotlin
  framework is built for `iosSimulatorArm64`, while a generic "simulator"
  also asked for x86_64; Gradle on the build server gets 4 GB of memory
  (the project's frugal settings are for a developer machine and are not
  enough to link the iOS framework); compiler errors are emitted as
  annotations, visible on the run page without admin rights.
- CI: `actions/setup-java` v5 instead of the deprecated v4.

## v1.11.172 — 2026-10-07

- **The hub no longer drops its link to a host because of one failed
  request.** The hub has one SSH connection per host for everything —
  polling, pages, logs, signing in to the host; an error in any request
  (including one cancelled by the browser or one that missed its deadline
  on a loaded host) closed it entirely, cutting everything else on it —
  hence "ssh: unexpected packet in response to channel open", EOF on sign-in
  and "host unreachable" for a live host, especially during an image upload
  and long operations. Now the connection is closed only if it really is
  dead (an SSH keepalive check), and one busy with running requests is not
  closed for idleness either.
- **Large transfers use their own SSH connection** (image archives,
  machine and cluster images, file browser files, backups): gigabytes no
  longer clog the host's shared connection.
- Signing in to a host is retried over a fresh connection if the channel
  breaks.
- "Unreachable" from the second failed poll in a row, not the first: a
  live host can fail once under load or in the first minute after a hub
  restart.
- The background operations indicator polls hosts less often and with more
  time to spare.

## v1.11.171 — 2026-10-07

- **"Update all" no longer skips hosts that are "unreachable" only on the
  first poll after a hub restart.** All outdated hosts are queued except
  those already updating and those that failed last time (those come with
  the "retry failed" checkbox). The job checks the connection itself
  before installing on each host (up to 3 attempts within a minute): a
  host without one is skipped, and the log ends with the result "updated,
  skipped without a connection, install errors". The same goes for the
  automatic run after a hub update.

## v1.11.170 — 2026-10-07

- **"After the hub update, update nkt on all hosts":** with the checkbox
  ticked, updating the hosts after the hub restarts starts by itself,
  without a second confirmation window — the job log opens at once.
  Outdated reachable hosts are updated; those already updating, unreachable
  ones and those that failed last time are skipped. If there is nothing to
  update, it says so. The manual "Update all" button still asks for
  confirmation.

## v1.11.169 — 2026-10-07

- CI: the mobile app build no longer runs on release tags — GitHub does not
  check the paths filter for tag pushes, so every `v1.11.x` tag started it
  again.

## v1.11.168 — 2026-10-07

- **The third batch of long operations runs as jobs** (log, "Jobs", the
  background operations indicator):
  - issuing and renewing a certbot certificate — formerly background work
    with its own in-memory list, invisible in "Jobs" and lost on an nkt
    restart;
  - scanning a host for vulnerabilities (on the host and via the hub);
  - on the hub — "Update the database" for vulnerabilities and ClamAV (if
    the database is already being updated on schedule, the job waits for
    that result) and "Collect now" in monitoring.
- **Long host calls from hub jobs** — downloading and removing packages,
  removing Kubernetes from a cluster node, generating locales in scripts —
  run as host jobs: the hub waits for them, copying the log into its own
  job, and cancels them along with its own. It used to be a single request,
  and the host's limits (4 minutes per request, 2 for the reply) cut
  apt-get or kubeadm off halfway. Checking a compose stack, scanning images,
  removing a site and the WireGuard mesh return data to the hub — those
  limits are lifted for them (up to 30 minutes).

## v1.11.167 — 2026-10-07

- CI: the mobile app build (Android and iOS) runs only when the app itself
  (`mobile/`) changes, not on every commit — it used to be triggered by the
  `VERSION` file, i.e. by any push, together with the costly macOS build.
  The signed APK for a release is still built by `release.yml`.

## v1.11.166 — 2026-10-07

- The "Interface has been updated — reload the page" bar shows on top of an
  open window too (the update log window used to hide it).
- Verified in a browser: after a hub update the page reloads by itself —
  with the log window open or closed; if the hub has not answered with the
  new version within 3 minutes, the page says so.
- Dependencies: `source-map-js` 1.2.2 in the web interface and the docs
  site (a denial-of-service issue in source map parsing, build tooling
  only).
- Docs: fixed the site build (the Android beta release name).

## v1.11.165 — 2026-10-06

- **After a hub update the page reloads by itself again.** The update log
  window in About asked for the job from the hub itself rather than from
  the hub's machine, where jobs live — and saw neither the lines nor the
  end of the job, so the page never started waiting for the restart (the
  hub did update). Now the window looks where the job is, and waiting for
  the restart relies on the job itself, even with the window closed. If
  the hub has not answered with the new version within 3 minutes, the page
  says so and tells where to look for the install log.

## v1.11.164 — 2026-10-06

- **Uploading from the computer for longer than two minutes no longer
  "breaks off".** The file arrived whole, but the host's reply could not
  be sent anymore: the server has a common two-minute write limit from the
  start of the request, and the upload only extended the read limit. Now
  both are extended — for image archives, your own machine images and
  uploads as jobs. If the connection still breaks after the transfer, the
  interface takes the result from the job instead of saying "failed".
- **"The interface has been updated — reload the page".** A tab opened
  before the hub or a host was updated runs the old interface code (and,
  for example, uploaded files without a job); now it notices the new build
  on the server by itself and shows a bar with a button.
- If nkt on the host is older than the hub and cannot upload as a job, the
  upload window says so and suggests updating the host.
- The upload job's bar ends the transfer at 100%, not 99%.

## v1.11.163 — 2026-10-06

- **More long operations run as jobs** (with a log and in the background
  operations indicator): extracting an archive in the file browser,
  generating locales, deleting a user together with the home directory; on
  the hub — applying a manifest to several clusters (one step per cluster,
  the `kubectl` output in the log) and "Start all" / "Stop all" for nkt on
  hosts.
- Read-only operations that go over hosts and clusters one by one
  (comparing a manifest across clusters, scanning a pipeline repository,
  finding and checking machines to import, the host's sudo details and
  changes) wait up to two minutes instead of being cut off by the browser
  after 30 seconds.
- Closing the tab while a cluster image or a file browser batch is
  uploading now asks first.

## v1.11.162 — 2026-10-06

- **The hub update no longer hangs at 50%.** Downloading the release from
  GitHub had no time limit: a stalled connection held the job forever.
  Now, if not a byte arrives for 60 seconds, the download is retried once,
  and then the job ends with "the download stopped at N%"; the whole
  update is limited to 30 minutes. Downloading the release when installing
  nkt on hosts gets the same limit.
- **The hub update log shows steps:** the checksum file, downloading the
  binary with percentages (one already downloaded by an earlier attempt is
  taken from the cache if its checksum matches), the systemd unit, install
  and restart.
- The app's beta release is called "Android <version> (beta)"; running the
  workflow again renames an already published release too.

## v1.11.161 — 2026-10-06

- **Background operations indicator** — an "N operations" button in the
  bottom right corner of any section while something is running: on a host
  — its jobs, on the hub — the jobs of the hub and of every online host,
  with the host name, step and percentage; a click opens the log. A long
  operation no longer "disappears" when you leave the section or go to the
  hub.
- **Uploading from the computer is a job from the first byte** (Docker,
  Podman and LXD image archives and your own machine image): the job is
  created before the transfer starts, its log opens at once, and the host
  writes the percentage of the bytes that have arrived — the progress is
  visible in the host's "Jobs" and in the indicator. After the transfer the
  same job runs `docker load` (with the checkbox) or moves the machine image
  to the libvirt directory. Moving between sections and to the hub does not
  interrupt the transfer; a broken-off transfer (closed tab, lost
  connection) is a job error with the percentage where it stopped, and no
  partial file is kept.

## v1.11.160 — 2026-10-06

- **Long operations that still waited for a request reply now run as
  jobs** with the log window; closing it interrupts nothing:
  - removing Kubernetes from a node — the request used to break off after
    30 seconds, leaving `kubeadm reset` / `k3s-uninstall` half done;
  - stopping and restarting an LXD instance, taking a snapshot and
    restoring it — a machine shuts down longer than the command limit;
  - "Save" for Docker images — `docker save` one step per image, the
    archives show up in the "Image archives" card;
  - updating and removing snap/flatpak packages;
  - updating and rolling back the hub itself — the browser no longer
    breaks off the release download; the page waits until the hub answers
    with the new version;
  - "Update all" on hosts — one hub job instead of a loop in the browser:
    leaving the page no longer leaves some hosts without the update;
  - deleting a host with cleanup on it.
- **AI:** a model answer that takes longer than two minutes is no longer
  cut off — requests to the model live as long as the settings allow (up
  to 30 minutes).
- An LXD instance name is checked against LXD's rules in its actions too.

## v1.11.159 — 2026-10-06

- **Docker and Podman images by link.** In the "Image archives" card the
  "Add image…" button opens a window: by link (http/https) the host itself
  downloads the `docker save` archive as a background job — the window can
  be closed, and after a dropped connection or an nkt restart the download
  resumes where it stopped; an optional sha256 checksum is verified. Or
  as a file from the computer, as before.
- **"Load into Docker/Podman right away" checkbox** (on by default): `load`
  runs as a job right after the download or transfer. For a file from the
  computer the server starts it as soon as the file has arrived — nothing
  depends on the window after that; while the file is being sent, the
  browser asks before the tab is closed.

## v1.11.158 — 2026-10-05

- **The mobile app is rewritten in Kotlin Multiplatform** (`mobile/`):
  one codebase for Android and iOS, Clean Architecture, Koin, navigation
  with breadcrumbs (`Hosts › web-1 › Containers › acme-app`, each link
  goes back to its level), details as separate pages. iOS is only built in
  CI for now and is not published to the App Store.
- **Terminal:** typing on the phone keyboard no longer doubles letters,
  Backspace works on an empty line too; the keyboard no longer covers the
  screen; the “tmux ▾” button is a reliable menu of tmux actions (windows,
  splits, scrolling, detach); after a dropped connection the app
  reconnects to the same tmux session by itself.
- Sign-in: a wrong password shows the hub's answer instead of “the
  session has ended”; the form scrolls above the keyboard.
- Empty lists from the server (`null`) no longer break screens (e.g. “Hub
  jobs” on a fresh hub); sizes and times in configurations are readable.
- The old `android/` app is removed.

## v1.11.157 — 2026-10-05

- **The GitHub APK build tolerates line breaks in the key:** spaces and line
  breaks in the `ANDROID_KEYSTORE_BASE64` secret (left by copying from a
  terminal) no longer break the build; a key that does not open with the
  password is reported right away and clearly.
- The signing key alias is the repository variable `ANDROID_KEY_ALIAS`
  (`nkt` by default), not a secret: as a secret, GitHub masked the word
  “nkt” across the whole build log. A separate key password is needed only
  when it differs from the keystore password.

## v1.11.156 — 2026-10-05

- **A beta release of the Android app apart from nkt:** a manual
  “android-beta-release” run in Actions builds a signed APK and publishes it
  as a pre-release `android-v<version>-beta`; the app shows its version as
  `<version>-beta`. Hubs do not offer such a release as an update.
- With an nkt beta tag (`vX.Y.Z-beta`) the app in the release is marked
  `-beta` too.

## v1.11.155 — 2026-10-05

- **`nkt passwd -random` prints the password only to a terminal.** With
  redirected output (a file, CI, a journal, `docker compose exec -T`) the
  command refuses before changing the password — the generated password
  does not end up in logs in clear text.

## v1.11.154 — 2026-10-05

- Security check (gosec): the command-line message catalogs are marked as
  texts, not credentials — like the other catalogs.

## v1.11.153 — 2026-10-05

- **English without Russian leftovers.** The English interface no longer
  shows Russian text:
  - finding captions on the Map;
  - the “same certificate as…” note in Certificates and Problems;
  - snapshot-mode notes in Overview;
  - tool explanations in Virtual machines;
  - a host's install error reason on the hub;
  - the host details sent to the model (AI);
  - hints in the `.env` templates of the deployment examples.
- **The service journal is in English** (`journalctl`), error texts
  included.
- **A bilingual command line:** help, `scan`, `users`/`passwd`,
  `hub delete`/`hub import` — Russian with `LANG=ru*`, English otherwise.
- A test walks every GET route of the host and the hub in English and
  fails on any untranslated string.
- Fixed: the kubeconfig request on the fixtures stand failed with a
  server error.

## v1.11.152 — 2026-10-05

- **Android app in English:** the whole interface is translated; the
  language follows the phone or the choice (“Русский / English”) on the
  sign-in screen and in About, and switches instantly. The server answers
  the app in the chosen language — errors, job logs, alerts.

## v1.11.151 — 2026-10-05

- **Android app — host management:** “+” in the host list adds a host
  (password, own key or a hub key — then the `authorized_keys` line is
  shown) and optionally installs nkt right away; a row's “⋮” menu has
  install, update to the hub's version or reinstall of nkt as a hub job
  with a live log, the install log, moving to a group, and deleting (from
  the hub only or cleaning the host). The list is grouped and an outdated
  nkt version is visible at once; groups are created, renamed and deleted
  from the app.

## v1.11.150 — 2026-10-05

- **Android app in releases:** every release carries a signed
  `nkt-android-<version>.apk` (when the repository secrets hold a signing
  key); the app version now matches the nkt version and is shown in the
  app's About screen.
- **Docs:** a new “Android app” page — installation, sign-in, sections,
  notifications, building and signing; the app is added to Features.
- The app's About screen has “Forget certificate” for a hub reinstalled
  with a new self-signed certificate.

## v1.11.149 — 2026-10-05

- **Android app — on par with the web UI:**
  - findings have jump buttons: to the certificate, container, service,
    Firewall, Fail2ban, the map; “Open file” opens the config right away;
  - a Docker container has “Inspect”: variables with their origin
    (container, over the image, from the image), values only for an admin
    via “Show values” (audited), image, command, ports, volumes, networks;
    when Docker is not installed, the screen says so;
  - Usage is reworked: source (Docker, Podman, LXD, Libvirt, Kubernetes
    pods and nodes, the host itself), CPU first, node and namespace
    filters, up to 8 picked subjects on the chart;
  - Availability has a filter by target source, Kubernetes targets apart;
  - on the map, listeners of one service beyond 4 fold into one node with
    a list of ports;
  - a new “Malware (ClamAV)” section: install, signature update, host and
    image scans — as jobs with a live log;
  - the host list shows the group, Kubernetes role and sudo state
    (passwordless in red);
  - server messages always come in Russian, matching the app's UI.

## v1.11.148 — 2026-10-05

- **Android app — hub sections:** the host list's menu button opens
  Alerts, Hub jobs, Monitoring, Fail2ban and Deployments. Each event has a
  “To host” button that opens the host right at the relevant section. A
  bell shows the unread count.
- **Phone notifications:** a switch in Alerts; every 15 minutes the app
  checks the hub journal and shows events of the kinds the hub notifies
  about (same as Slack/Telegram). Tapping one opens the host.
- **Jobs:** a list with a status filter, a live log with steps and a
  “Cancel job” button — for a host and for the hub.
- **Fail2ban:** on a host — jails, bans, “Ban IP” and “Unban”; on the
  hub — every banned address in the fleet, ban and unban on all hosts as a
  job with a log.
- **Hub monitoring:** what needs attention (disks, leaks, availability
  drops) with a jump to the host, CPU/memory/disks per host, Kubernetes
  cluster nodes.
- **Deployments:** pipelines with their last deployment, “Deploy”, “Dry
  run”, log, history with rollback, old stacks left on a previous host —
  “Remove” or “Forget”.
- **Host reboot:** in the host's “⋮” menu — first shows what is running
  and what will not come back by itself.

## v1.11.147 — 2026-10-05

- **Android app:** API responses in the tests are recaptured from the
  current server — the app's models are compatible with this nkt version.

## v1.11.146 — 2026-10-05

- **Site:** the home page has 21 tiles instead of 11 — each with a
  “Learn more” link to its docs page: the resource map, containers,
  virtual machines, Kubernetes, availability and load, system, alerts,
  hub monitoring, clusters, deployments and more.

## v1.11.145 — 2026-10-05

- **Docs:** “Hub monitoring” has its own page in the site menu; the hub
  page lists the sections in hub menu order, including Monitoring,
  fail2ban and Jobs.

## v1.11.144 — 2026-10-05

- **Docs: screenshots refreshed.** All sections are reshot (ru and en),
  with new shots of container Inspect, image archives, ClamAV and the host
  reboot window; the screenshot script also covers the deployment windows
  (description, examples, deletion by plan).

## v1.11.143 — 2026-10-04

- **Docker container “Inspect”** — an icon in the container row: all
  environment variables with their source (container, over image, image),
  the image and whether it is current, state, restarts, command, limits,
  ports, volumes, networks, labels and the full JSON. Variable values are
  hidden; an administrator reveals them after a confirmation, and the
  reveal is recorded in the audit log.

## v1.11.142 — 2026-10-04

- **Deployments and `.env`.** If `.env` changed since the last deployment,
  containers are force-recreated, so new values arrive with podman as well
  as docker. The dry run names `.env` variables that reach no container
  (compose uses `.env` only to substitute `${NAME}`). After saving `.env`
  in “Access”, a hint says it reaches the hosts with the next deployment.

## v1.11.141 — 2026-10-04

- **Deployments: port conflicts inside a stack.** Two publications of the
  same host port on overlapping addresses (`0.0.0.0:8080` and
  `127.0.0.1:8080`) are now a dry run problem, and the deployment refuses
  before touching any host — before, it surfaced as “port is already
  allocated” on `compose up`.
- “Deployments” shows an “experimental feature” banner, like “Clusters”.

## v1.11.140 — 2026-10-04

- **Pipeline deletion by plan.** The window shows where this pipeline's
  stack is deployed and what happens to it: “removed”, “kept — the same
  stack belongs to another pipeline”, “host unreachable”. A stack shared
  with another pipeline is no longer wiped; hosts the pipeline never
  deployed to are not touched; hosts are picked with ticks.
- **“Only remove from selected”** removes the stack from the ticked hosts
  while the pipeline stays and runs on the rest (the hosts leave its
  description).

## v1.11.139 — 2026-10-04

- **Deployments: changing the host and the stack name.** The Hosts and
  Stack fields in the pipeline editor edit the description right away —
  Save no longer keeps the old host. The hub remembers where the stack is
  deployed: a new host is deployed without the previous one, the old stack
  is removed there after success, and if the previous host is unreachable
  the pipeline shows “stack left” with Remove and Forget. A new stack name
  on the same host is a replacement: the old one stops while the new one
  starts and is restarted on failure. Data is not carried over — the dry
  run warns about it.
- Dry run: a container name taken by another project is a problem before
  deploying; a site moving while DNS points to the old host gets a clear
  message.
- Host names in the description are case-insensitive; an unknown one
  comes with suggestions.

## v1.11.138 — 2026-10-04

- **Narrow sudo:** when the hub's key is gone from a host, the hub no
  longer advises full passwordless sudo — it says the key is missing and
  gives a command that puts only the hub's public key there (once, with
  your own password). If an operation does not support narrow sudo, the
  hub names it.
- **“Containers & VMs”:** the “install” banner no longer lingers for
  installed Docker, Podman, LXD and libvirt — the host checks this right
  away instead of relying on the last scan.
- **Hub “Monitoring”:** a long disk name no longer overflows the window —
  it is truncated, the full name is in the tooltip.

## v1.11.137 — 2026-10-04

- **“Load” and “Availability” no longer stall the host.** Charts, the
  ranking and the schedule read hourly summaries instead of millions of
  per-minute samples (tens of times faster on a host with Kubernetes);
  long reads use a separate pool and do not hold the database, so the
  host stops dropping off the hub meanwhile. Per-minute samples are kept
  for three days, summaries for at least 90 days; the first start after
  the update builds the summaries from history once.
- **Kubernetes availability.** A control plane probes Ingresses,
  NodePort and LoadBalancer services and cluster nodes — the section used
  to be empty on a host running only a cluster.
- **Kubernetes nodes.** CPU and memory of every node, workers included;
  “Load” gets a “Kubernetes · nodes” source, node and namespace filters
  and an object picker instead of an anonymous “Other”.
- **Hub “Monitoring”:** hosts look like the host list (groups, bars,
  “k8s · control plane / worker” and cluster labels), nodes without a hub
  host are shown separately; pods carry their node, with cluster, node
  and namespace filters.
- **Alerts:** the kind filter lists every kind, “forecast” included.
- Target availability “over 24 hours” took in up to a day too much — fixed.

## v1.11.136 — 2026-10-04

- Security: outside the sandbox and without systemd, only programs from a
  closed list are started; background actions (reboot, stopping ClamAV)
  take their context from the request or job instead of an empty one.

## v1.11.135 — 2026-10-04

- **Audit log**: the kind filter now lists every kind present in the
  host's log (`clamav.*`, `fail2ban.*`, `system.*`, `image.*`…) instead of
  the old nine — the list comes from the entries themselves.

## v1.11.134 — 2026-10-04

- **Links to where a problem is fixed.** An “undeclared listener” has
  “Port N in Firewall” (the port's rules and socket highlighted) and “On
  the resource map”. Vulnerabilities have “To package” and “To
  containers”; malware hits have “Open in files” (the file's row in the
  browser), “Configs” and the container; the target row or card is
  highlighted.
- **ClamAV runs as jobs.** Install, database update and scans are host
  jobs in the standard log window; “Cancel” now really stops clamscan.
  Any job can be cancelled right from its log window.
- **Hub alerts lead to the host**: a button opens the right section of
  the host with the item highlighted — new findings, banned addresses, a
  disk, a container, an availability target.
- **Resource map**: dragging no longer selects text or stutters at high
  zoom; ports of one service above a threshold (set above the map, 4 by
  default) fold into one node whose window lists the ports, each linking
  to its own section.
- **Load**: CPU opens by default, then memory; the source is the first
  one with data; a new “Whole host” source.
- **Logs**: the unit list shows installed services only.

## v1.11.133 — 2026-10-04

- **Installing Docker and libvirt/KVM** with a bar and a button right in
  the "Containers and VMs" tabs, like Podman and LXD.
- **Image archives** for Docker, Podman and LXD: save (export) an image to
  an archive on the host, download it to your computer, upload an archive
  from your computer (with progress, via the hub too), load it into
  Docker/Podman or import it into LXD, as background jobs. Machine images
  can be downloaded to your computer.

## v1.11.132 — 2026-10-04

- **Host reboot**, always in "System settings" and in the "Reboot
  required" bar on "Overview" and in "Packages". The window shows how much
  is running now (containers, LXD, machines, services) and lists what will
  not come back by itself after the reboot; the reboot runs only after a
  confirmation checkbox.
- **The "Hosts without nkt" bar can be closed**; it comes back only if a
  new such host appears.
- **"Create group"** in the host toolbar now comes after "Update all".

## v1.11.131 — 2026-10-04

- **"Monitoring" docs** with screenshots of both tabs.

## v1.11.130 — 2026-10-04

- **"Monitoring" history in the hub export**, behind a separate checkbox
  (the file gets noticeably larger). The import plan has its own section:
  hosts by name; history is added where there is none, and where there is
  some, it is skipped or merged (missing hours and days are added,
  existing ones are left alone).

## v1.11.129 — 2026-10-04

- **"Monitoring" on the hub**: a section below "Alerts" with
  "Availability" and "Load" tabs across all hosts, from the hub history
  (summaries from hosts once an hour, hours for 90 days, days for a
  year); each container, machine and pod separately, charts on click,
  heatmaps by hour of week.
- **Forecasts and hints**: when a disk fills up, memory and CPU at their
  limit and their growth, a likely memory leak, a target availability
  drop, latency growth, what to move off an overloaded host, a quiet
  window for maintenance; a button to the host section where it is
  handled, and model analysis.
- **"Forecast" alerts** with configurable thresholds (a window with a
  diff); they also go to Telegram, Slack and webhooks.

## v1.11.128 — 2026-10-04

- **The host collects its own load series**: CPU, memory, load and the
  usage of each file system, once a minute along with the other metrics,
  and serves hourly summaries (host, disks, each container and machine,
  availability targets) via `/monitor/summary`. This is the base of the
  upcoming hub "Monitoring" section with forecasts.

## v1.11.127 — 2026-10-04

- **"Installing nkt on hosts" in "About"**, next to the "Danger zone":
  pick hosts (checkboxes cleared, "Select all / Clear all", each host's
  state) and a regular installation runs on each as a hub job, three hosts
  at a time; a host with another hub's nkt is skipped.
- **After an import, the hub checks the hosts by itself**: where nkt is
  missing, the host is "not installed" (gray, with installation), and a
  "Hosts without nkt: N → Install" bar appears above the list.
- **Moving narrow-sudo hosts.** Importing a full export carries over the
  previous hub's signing key; hosts narrowed by it keep working with the
  new hub, and on an nkt install or update the hub replaces their key
  with its own (the new `hub-sudo rekey` operation signed with the
  previous key).

## v1.11.126 — 2026-10-04

- **An unreachable host: check now.** A click on the red (or gray "not
  polled") icon in the hub's host list polls the host right away rather
  than in a minute; the icon spins while polling.
- **Messages switch language with the interface.** Blue and red messages
  after actions (update started, service restart, firewall rule and
  others) used to stay in the language they appeared in; now they are
  translated when shown. Texts that come from the server (errors) stay as
  they came.
- **Resource map: node details in a window.** A click on a node opens a
  window with its kind, state, findings, all parameters in full and a
  button to the service; the panel next to the title is gone.

## v1.11.125 — 2026-10-03

- **nkt repairs its outdated fail2ban filter by itself.** The `nkt-manual`
  jail filter from nkt 1.11.x (without `<HOST>`) passed the configuration
  check but broke the whole fail2ban reload, leaving the server without
  jails, `sshd` included ("jail 'sshd' does not exist"). Now the host
  replaces such a filter when nkt starts and every half hour and reloads
  fail2ban; the audit log records it.

## v1.11.124 — 2026-10-03

- **The fail2ban configuration check writes only jail and filter files**
  into its temporary copy: a path outside `jail.d/` and `filter.d/` or
  with `..` is rejected (per the CodeQL scanner).
- **The reason a jail did not start** no longer includes the multi-kilobyte
  fail2ban command lines: the start and the error itself remain.
- **The site docs** are brought up to date: the sudo mark from a live
  check and the "hub's sudo" window, how the hub address is passed for
  fail2ban, and the hub fail2ban screenshot with "To hosts".

## v1.11.123 — 2026-10-03

- **fail2ban templates to hosts are safer.** “Check” is a hub job: the
  host checks its whole fail2ban configuration together with the
  template, so a configuration that was broken before the template (a
  jail without a filter) shows up right away and such a host is left
  out. Before the jail, the hub's ban protection is set (the hub address
  as the host sees it); after the reload the host checks that all jails
  are running and rolls the files back otherwise; a banned hub is
  unbanned right away. All hub fail2ban jobs run in one queue. A host
  with an old nkt is skipped with a request to update.
- **The hub sends its address to a host right away** if the host has no
  protection (for example, fail2ban was just installed), not after six
  hours.
- **Jails that fail2ban did not start** are shown separately, with the
  reason from the log; previously they were listed as “disabled”, and
  “enable” changed nothing. A new finding: the fail2ban configuration
  fails its check.
- **Editing the manual `nkt-manual` jail** opened an empty draft instead
  of its file; fixed (version history too).

## v1.11.122 — 2026-10-03

- **fail2ban on the hub: templates to selected hosts.** The hub's
  template panel shows standard and custom templates, each with “To
  hosts”: pick hosts (checkboxes cleared, “Select all / Clear all”), a
  required “Check” with a file diff per host, then “Apply”, a hub job
  running three hosts at a time that applies exactly what was checked;
  on error the host rolls its files back. Each host provides its own text
  of a standard template; hosts without the required program are skipped.

## v1.11.121 — 2026-10-03

- **The "narrow sudo" mark is finally saved.** The `narrow` state failed
  the hub database check and was silently not written: after narrowing,
  the mark stayed as it was, red or "?". It is now stored in a separate
  column, carried over by export and import, and a write error goes to the
  service log. Hosts already narrowed get the green mark on the first
  check: open the "hub's sudo" window or update nkt on the host.

## v1.11.120 — 2026-10-03

- **The old hub-sudo instructions fit on one line.** The commands for a
  host narrowed by nkt v1.11.111–1.11.117 are now joined with `&&` and can
  be copied from the error window as a whole; there is also a `sudo sh -c`
  variant for signing in as a user with a password.

## v1.11.119 — 2026-10-03

- **Narrow sudo: `nkt.env` in the signed request.** When installing and
  updating via `hub-sudo`, the file with the admin password is no longer
  placed in a temporary directory on the host and checked by hash: its
  content arrives in the request signed by the hub.
- **Hosts narrowed by nkt v1.11.111–1.11.117** are not compatible: an
  update from the hub fails with instructions. On the host, as root,
  temporarily restore full sudo, then press "Reinstall" and "Narrow sudo".

## v1.11.118 — 2026-10-03

- **The sudo mark follows a check of the host after every operation.**
  After installation, update, narrowing and rule removal, the hub looks
  at what is really allowed without a password. Previously, reinstalling
  a host with the hub key turned the mark green even if another rule
  still granted full sudo, and removing the rule left it "unknown".

## v1.11.117 — 2026-10-03

- **Temporary files on hosts are owner-only.** The staging directories
  for nkt installation, the ClamAV database, the apt proxy and nkt-edge
  are created by a single `mkdir -m 700` (a taken name is an error rather
  than someone else's directory), and `nkt.env` with the admin password
  is `0600`. sudoers rules and `authorized_keys` edits go through
  `mktemp` instead of fixed names in `/tmp`, and k3s downloads go to
  `/var/lib/nkt-k3s`, which only root can write to, so a file can no
  longer be swapped between the check and the installation.

## v1.11.116 — 2026-10-03

- **Fixes from the security scanners.** Deployment git: the "--" before
  the repository address and ref is now right in the git call, and the
  checkout commit is written to HEAD instead of being passed as an
  argument. hub-sudo: a file close error after a failed copy is no longer
  lost.

## v1.11.115 — 2026-10-03

- **The "hub's sudo" window checks the host live.** When it opens and on
  "Check again", the hub looks at what is really allowed without a
  password: if sudoers was edited by hand, the mark in the host list
  corrects itself.
- **Where full sudo comes from.** If another rule grants it, the window
  shows the sudoers lines (file:line, user or group). On a narrowed host,
  a separate line about just this user can be disabled, with a visudo
  check and a `.nkt-bak` copy; the window warns if the user has no
  password. Group and shared rules are left alone.
- **Pressing "Narrow sudo" again** on an already narrowed host no longer
  asks for passwordless full sudo; it records "already narrowed".

## v1.11.114 — 2026-10-03

- **Host accounts: groups, editing, deletion.** "Add" and "Edit" open one
  window with a diff before saving: shell, passwordless sudo, groups as
  checkboxes (`docker`, `sudo`, `adm` and other common ones first, then
  all with search; `docker` warns that it amounts to root), keys (remove
  a single one or add several). The list gains a groups column and a
  "hub" mark. Deletion can take the home directory too; root and the hub
  user cannot be deleted, and cutting off the hub's key or sudo needs a
  confirmation.

## v1.11.113 — 2026-10-03

- **A "Danger zone" in "About": remove nkt from all hosts.** A full export
  comes first and is required (the hub checks too), then the host list,
  unticked, with "Select all / Clear all", what to remove (as when deleting
  one host), the typed word "delete" and a hub job three hosts at a time;
  where the cleanup succeeds, the host leaves the hub.

## v1.11.112 — 2026-10-03

- **Narrow sudo: cleanup and ClamAV.** A narrow-sudo host now supports
  cleanup when the host is deleted and the ClamAV database from the hub,
  as signed `hub-sudo` operations (cleanup in one call, step by step in the
  report). Installing nkt-edge on such a host is refused right away, with
  instructions, instead of failing mid-job. The docs are corrected: hub
  scripts are not affected by narrow sudo.

## v1.11.111 — 2026-10-03

- **"Narrow sudo" for hosts installed earlier.** The Sudo column has a
  "narrow sudo" button for full sudo; it, and a click on the mark, open
  "The hub's sudo" window: the state, the `hub-sudo` operations, the
  sudoers rule, "Narrow sudo" and "Remove the nkt rule". Before replacing
  the rule the hub checks that `hub-sudo` exists on the host (an old nkt
  has to be updated first).

## v1.11.110 — 2026-10-03

- **Narrow sudo.** The first installation of nkt as a user with
  `NOPASSWD: ALL` narrows it right away: without a password the hub may
  only run `nkt hub-sudo`, which runs as root only requests signed by the
  hub's key (derived from the master key) and only operations from a fixed
  list: installing and updating nkt (files checked against signed hashes),
  the service, its journal, the nkt admin password, the apt proxy. An old
  request cannot be replayed. It works for any build and without GitHub.
  The host list shows a green "narrow sudo" shield.

## v1.11.109 — 2026-10-03

- **Documentation:** the hub hosts screenshot now has polled hosts and
  the red passwordless sudo mark.

## v1.11.108 — 2026-10-03

- **Passwordless sudo in red.** In the host list, "passwordless" is now a
  red ⚠ (dangerous: signing in as this user means root at once), next to
  the "remove NOPASSWD" button; "password required" is a green check and
  "unknown" a grey question mark.

## v1.11.107 — 2026-10-03

- **One description window for new and saved pipelines.** A saved compose
  pipeline ("Description") gets the same "from a link" block, filled from
  the description: the link, hosts, stack name and site service; "Fill in
  the description" rebuilds it with a diff before saving. The link is kept
  as a `# compose: …` line in the description (older ones are rebuilt from
  `repo:`). The pipeline name is shown next to the edit note. The docs
  explain what the stack name means.

## v1.11.106 — 2026-10-03

- **Updating the hub, then the hosts.** The "Update the hub" confirmation
  has an "After the hub update, update nkt on all hosts" checkbox, on by
  default: after the hub restarts, the page opens "Hosts" with the "Update
  all" window.

## v1.11.105 — 2026-10-03

- **A "login:token" token and sign-in like ordinary git.** In "Access" the
  token can be entered as `login:token`; before, the whole string went as
  the password and Forgejo rejected it. The hub signs in after the
  server's request, like `git push`, instead of a header sent in advance;
  the system's saved passwords (`credential.helper`) are no longer mixed
  in. The access check shows the last four characters of the saved token.
  Verified on Forgejo 16.0.5.

## v1.11.104 — 2026-10-03

- **Repository access, explained.** "Access" in the new pipeline window
  takes the compose link already pasted (not the template placeholder
  address); if the description is still the template, the check says so.
  Instead of git output, the reason is given in words: private or missing,
  token rejected (with the permission needed in Forgejo/Gitea, GitHub,
  GitLab), ssh key does not fit, server unreachable. The GitLab token uses
  the login `oauth2`. After keys are saved, the old "private" note goes
  away and the "set" marks refresh.

## v1.11.103 — 2026-10-03

- **"Fill in the description" from the file itself.** For your own link
  the hub fetches the compose file (a private repository with the keys
  from "Access") and builds the description from it: the site is the web
  service by image ports (databases skipped), with a "Site: auto / service
  / no site" choice, `files:` for files next to it, `images:` for services
  built from source, notes on unversioned images and outside publications,
  and a `.env` template from `${…}`. A private repository without keys gets
  a hint to set "Access".

## v1.11.102 — 2026-10-03

- **"Access" straight from the pipeline window, with an access check.**
  The description window has an "Access" button: for a new pipeline it
  first saves it under the entered name (disabled without a name) and opens
  the same window as in the list. On opening and after saving the keys,
  the "Access" window checks the repository (`git ls-remote`: access,
  branch) and the registry if one is set; the result is shown in place.

## v1.11.101 — 2026-10-03

- **Forgejo example:** the `.env` template notes that Forgejo forbids
  `admin`, `api`, `user`, `org`, `login` and other service names for
  `FORGEJO_ADMIN_USER` (the deployment failed with `name is reserved`).

## v1.11.100 — 2026-10-03

- **A Forgejo example instead of Gitea, without the install wizard.**
  Forgejo 16.0 (rootless) + PostgreSQL 17: settings from the environment,
  registration closed, and the administrator created from `.env` by the
  one-shot `forgejo-admin` service, so you can sign in right after the
  deployment. SSH is built in, on 2222. The old gitea example's data does
  not move over: remove that stack and deploy the new one.
- **One-shot services in a stack.** If `up --wait` only trips over
  services with `restart: "no"` that exited with code 0 while everything
  else runs and is healthy, the deployment succeeds (the log lists them).

## v1.11.99 — 2026-10-03

- **Go to whatever is responsible.** Findings get "Go to service nginx"
  ("Services" with the row highlighted) and "Go to container"
  ("Containers" with the row highlighted); the same buttons now appear in
  "What's broken" on the overview. The selected resource map node has a
  button to its service, config, container or tab (LXD, machines,
  Kubernetes), and an undeclared listener links to "Firewall".

## v1.11.98 — 2026-10-03

- **Hub "Alerts" has two tabs:** "Journal" (always opened first) and
  "Settings": what to record and notify about, outgoing webhooks, the
  Telegram and Slack bots. The journal no longer sits below the settings.

## v1.11.97 — 2026-10-02

- **Dry run: the site port without false errors.** If the image is not
  pulled on the host yet, its ports (`EXPOSE`) come from the registry
  without pulling (Docker Hub, ghcr.io, quay.io), not from the compose
  publications: the gitea example with `ports: gitea: ["0.0.0.0:2222:22"]`
  and `site.port: 3000` no longer fails with "image listens on 22". If the
  registry does not answer, it is a warning ("the site is checked after the
  deployment"), not an error. The text is more precise ("image declares
  only port …"), and other publications of the site service (gitea's SSH)
  are a plain note without "?".
- **`.env`: references to variables further down.** If a value uses
  `${X}` and `X` is set below it, docker compose substitutes nothing; the
  dry run now names the line and says what to move up.

## v1.11.96 — 2026-10-02

- **Documentation:** a screenshot of the "Edit host sections" window in
  the "Menu" section of the hub updates page (ru, en).

## v1.11.95 — 2026-10-02

- **Menu layout.** The hub's "About" has a "Menu" card: "Hub section
  order" (drag or arrows; hiding is not allowed) and "Edit host sections",
  with the order and a "show" checkbox for all hosts opened through the
  hub at once ("Overview" cannot be hidden). A hidden section only leaves
  the menu; a link still opens it. A diff is shown before saving, with a
  version history and "Reset to default"; the layouts are carried in the
  hub export.

## v1.11.94 — 2026-10-02

- **"Jobs" work like the alert journal**, on the hub and on a host:
  filters by state and kind, a text search (title, host, author, error)
  across all jobs rather than only the latest hundred, pages of 20, 50 or
  100, and date order by clicking "Started"; the choice is remembered in
  the browser. API: `GET /jobs` accepts `q`, `status`, `kind`, `limit`,
  `offset`, `order=asc` and returns `total` and `kinds`.
- Tables, pickers and sort hints now follow the interface language.

## v1.11.93 — 2026-10-02

- **Hosts on the hub:** only the first two or three characters of the
  address are visible, so neither the user nor the IP can be read (in full
  in the tooltip and via copy); the "Address" column moved next to "nkt",
  the freed space went to "Findings", and an empty gap now separates the
  action icons from "Findings".

## v1.11.92 — 2026-10-02

- **The hub export caught up with the hub.** The file now carries the
  deployment sites (the host and the pipeline by name; a site whose host
  is missing is not imported), the selected dry run checks and the `.env`
  history of pipelines (re-encrypted with the receiving hub's key), and
  the help site address with its history. The import plan has a "Sites"
  section with "skip / replace". The format is version 5; files of
  versions 1 to 4 import as before.

## v1.11.91 — 2026-10-02

- **Hosts on the hub: an even table.** Each host takes one line: a version
  mismatch and "unreachable" are icons with a tooltip, not a second line;
  action icons and finding counters do not wrap. Column widths are shared
  by all groups, so the columns line up and do not jump when the finding
  numbers change. The "Architecture" column is gone, and the headers are
  shorter: "f2b", "nkt", "Seen" (the full name is in the tooltip).

## v1.11.90 — 2026-10-02

- **Hosts on the hub:** the address is now always short, with only the
  beginning visible (`alex@127.…`); in full in the tooltip and via the
  copy icon. A short address used to fit the column in full. Machines
  inside a host show it the same way.

## v1.11.89 — 2026-10-02

- **Documentation:** the site's home page mentions the finding buttons and
  vulnerabilities "network-reachable first"; config checks are described
  more precisely (the written file is checked by the service and restored
  if rejected, and the service does not reload it); the quick start gives
  the real number of demo findings (over 70); new screenshots of Findings
  and the hub's hosts.

## v1.11.88 — 2026-10-02

- **Vulnerabilities by real danger.** The new default order is "by
  danger": vulnerabilities reachable from the network come first, then
  severity, and among equals the ones an update fixes. The "Network"
  column shows the ports: the package's service listens beyond loopback
  (the package is found from the process's binary), or a container with
  the image publishes a port. Filters "only reachable from the network"
  and "only with a fix". Works on the hub too. The previous order is "by
  severity".

## v1.11.87 — 2026-10-02

- **An empty hub suggests where to start.** While there are no hosts
  besides localhost, a card above the list offers three paths: add a host
  or import from another hub, open the hub's machine, try a deployment on
  an example (hello-app, httpbin). Next to it is help on a demo without
  servers.

## v1.11.86 — 2026-10-02

- **fail2ban on the hub: "Undo" and a guard against banning your own.**
  After a successful ban or unban on hosts, an "Undo" bar stays at the
  bottom of the screen for 15 seconds; it runs the reverse job on the same
  hosts. Banning an internal address (a private network, loopback,
  link-local, CGNAT) now asks for a separate confirmation listing such
  addresses.

## v1.11.85 — 2026-10-02

- **Action buttons on findings.** Below a finding is a way to where it
  gets fixed: "Open at line N" opens the file in "Configs" with the line
  highlighted, "Go to certificate" highlights the certificate's row in
  "Certificates", "Firewall" appears for ports open to the internet, "Go
  to malware" opens the right tab. A container in a restart loop or not
  running gets "Logs" in a window and "Restart"/"Start" with a
  confirmation and a live log.

## v1.11.84 — 2026-10-02

- **Hosts on the hub:** the address is cut to the column width (in full
  in the tooltip), and the icon next to it copies `user@address:port`,
  over http too, where the browser Clipboard API is unavailable. "Banned"
  shows only icons and numbers: a shield and the number, a red pause when
  fail2ban is stopped, "—" when it is not installed.

## v1.11.83 — 2026-10-02

- **Bots: the "⚠️ Findings" button works**; it used to answer with a
  "cannot unmarshal object" error. The reply is a block: address, state,
  nkt version and the ten most important findings with severity icons
  (🔴 🟠 🟡), in the bot's language. "🔎 Overview" is the same block
  without the list.

## v1.11.82 — 2026-10-02

- **Telegram and Slack bot messages are readable**: an event is a block
  with a bold header (icon, host, what happened, time) and text; new
  findings come as a list of up to three, then "…and N more", without the
  event number.
- **Time is in the bot's time zone**: "13:05", "yesterday 22:40", "Sep 30
  08:15" instead of ISO in UTC. The zone is in the bot settings and
  defaults to the hub machine's (the setup window shows which).
- **`/alerts`** merges identical events from different hosts within two
  minutes ("crem1, cg221 — new findings") and offers the hosts' "⚠️
  Findings" buttons. Alerts the bot sends by itself still arrive one by
  one, at once.
- **`/hosts` and `/status` no longer paint everything green**: 🔴
  unreachable or an error (with its text), 🟠 critical or high findings,
  🟡 medium, 🟢 no serious findings, ⚪ no data; worst first.

## v1.11.81 — 2026-10-01

- The edge HTTPS check builds the address from the validated name, only
  through `url.URL`, with no path, login or foreign scheme (a CodeQL
  finding).

## v1.11.80 — 2026-10-01

- **Outside checks no longer reach into the VPS's own network**: an edge
  with this role refuses to connect to loopback, private, link-local
  (cloud metadata `169.254.169.254`) and CGNAT addresses. The address is
  checked after DNS, so a name pointing inside does not help either. Such
  a check reports "blocked: not a public address".
- The n8n node builds with `n8n-workflow` 2.41 (the stable branch); the
  vulnerable lodash, form-data, uuid and axios are gone from the build
  dependencies. Dependencies install with `npm ci --ignore-scripts`.
- Hub import errors quote names from the file and strip line breaks.

## v1.11.79 — 2026-10-01

- **The n8n node ships with every release**: the
  `n8n-nodes-nkt-<version>.tgz` archive (checksum in `SHA256SUMS`) is
  unpacked into your n8n custom nodes directory, with no build from the
  repository needed.
- **The site documentation** is updated for API tokens, nkt-edge roles,
  outgoing webhooks, n8n and bots: the home page, the hub overview, ports
  and access, security, limitations, troubleshooting, and CI/CD (a dry run
  from CI before deploying). A new page is an **end-to-end example**, "A
  hub behind NAT, n8n, a bot and CI", with new screenshots.

## v1.11.78 — 2026-10-01

- **Hub export carries outside access**: API tokens (role, scope,
  addresses, expiry, secret), outgoing webhooks and the Telegram and Slack
  bot settings. Secrets are re-encrypted with the receiving hub's key;
  hosts in a scope are matched by name. If no host with that name exists,
  the token or recipient is not imported (otherwise the scope would widen
  to "all hosts"), and the import says so. Name matches are "skip" or
  "replace", as in the other sections.

## v1.11.77 — 2026-10-01

- The accidentally committed `nkt-edge` binary (11 MB) is removed from the
  repository; a built `nkt-edge` in the root is now in `.gitignore`, like
  `nkt`.

## v1.11.76 — 2026-10-01

- **A Slack bot** in "Alerts" → "Slack": alerts with buttons in channels
  and the /nkt command: status, hosts, alerts, pipelines, deploy and
  ban/unban with a confirmation button, and dryrun. Slack sends commands
  and button presses by itself, so a way in is needed: the new nkt-edge
  "callbacks" role (which accepts only `POST /callbacks/slack/…`) or a hub
  reachable from the internet. The hub checks every request with the
  Slack signature. Channels have roles, actions can be limited to a list
  of people, and everything goes to the audit log.

## v1.11.75 — 2026-10-01

- **A Telegram bot** in "Alerts" → "Telegram bot". Hub alerts come with
  buttons: "Overview" and "Findings" for a host, "Log" and "Retry" for a
  deployment. Commands: /status, /hosts, /alerts, /pipelines, /deploy and
  /ban, /unban with a confirmation button, and /dryrun; the bot sends the
  job outcome by itself. The hub polls Telegram by itself, so it needs
  neither an edge nor an open port. Chats have a read or admin role, and
  actions can be limited to a list of people; everything goes to the
  audit log.
- A ban on the hub machine started by an API token no longer fails: such
  jobs act as a hub admin.

## v1.11.74 — 2026-10-01

- **Outside checks from nkt-edge**: a new "outside checks" edge role. A
  hub behind NAT cannot see itself from outside, so its port 80 or HTTPS
  checks could be wrong; now an edge on a VPS runs them as the internet
  does: DNS, ports 80/443, HTTPS and the certificate. The "Sites" wizard,
  the site check and the dry run use such an edge by themselves (marked
  "checked from outside via nkt-edge"), and the edge's "Check from
  outside" button works for any name and ports. This role accepts nothing
  from the internet.

## v1.11.73 — 2026-10-01

- **n8n nodes**: the `n8n-nodes-nkt` package in `integrations/n8n`. The
  **nkt** node covers hosts and their findings, vulnerabilities and
  services, service and container actions, pipeline deploys and dry runs
  with waiting for the result and the log, hub jobs, IP bans and unbans,
  alerts, and any token API call. **nkt Trigger** receives the hub's
  outgoing webhooks and checks the signature; **nkt Alert Trigger** polls
  alerts when n8n cannot receive webhooks. Credentials are an API token
  with signed requests (which also work through nkt-edge). Ready
  workflows: alerts to Telegram, a nightly dry run, and banning addresses
  from a list. Building and installing are on the "n8n" documentation
  page.

## v1.11.72 — 2026-10-01

- **Outgoing webhooks** in "Alerts" → "Outgoing webhooks": the hub sends
  events to n8n, a chat bot or your own system by itself. Events: a host
  is unreachable or back, new findings and their resolution, a failed
  job, a reboot, bans, and a deployment that succeeded or failed. Each
  recipient has a choice of events, hosts and groups, and a text
  language. A POST of JSON with an HMAC signature (as on nkt's incoming
  webhooks), retries on failure, a "Test" button and the last delivery
  outcome. Nothing on the hub needs to be exposed.

## v1.11.71 — 2026-10-01

- **nkt-edge roles and several edges.** An edge has roles: "webhooks" and
  "API". With the API role the edge passes signed API token requests to
  the hub, so n8n in the cloud or CI can reach a hub behind NAT. Bearer,
  cookies, password login and websockets do not pass through an edge, and
  the token secret never reaches the VPS; the token needs the "through
  nkt-edge" box.
- There can be several edges (different VPSes and names), and the
  nkt-edge card lists them all. Roles change with the "Reinstall" button.
  The previous edge becomes the first in the list with the "webhooks"
  role; hub export carries all edges with their roles.

## v1.11.70 — 2026-10-01

- **Hub API tokens** in "About" → "API tokens": access for n8n, CI and
  scripts without a password. A read role (hosts, findings,
  vulnerabilities, alerts, job logs) or an admin role (also deploys, dry
  runs, IP bans, service actions). Scope: hosts and groups, an address
  list and an expiry. A token is presented with an `Authorization: Bearer`
  header or a signed request, where the secret never crosses the network
  and each signature works once. Hub management, the terminal, files and
  websockets are closed to tokens. Details are on the "API and tokens"
  documentation page.
- For polling: `GET /api/hub/events?after=N` returns alerts newer than a
  number; `GET /api/hub/jobs/{id}` and `/log` return a hub job and its log.

## v1.11.69 — 2026-10-01

- **Documentation:** the site's "Features" page caught up with FEATURES:
  deployments from Git, sites, nkt-edge, clusters and hub export; compose
  stack deployment (examples, ports on 127.0.0.1, `.env` with history,
  removal as a job) and the dry run with selectable checks are added.

## v1.11.68 — 2026-10-01

- **Deployment and dry run logs:** problems (`✗`) are bold red, warnings
  (`?`, `!`) bold orange.
- **Pipeline examples:** the chosen example is remembered, so filling in
  the description again (after changing hosts) no longer loses its settings
  (`service: plausible`, `files`, `env_keys`, `wait_timeout`). For your own
  link the `site:` block has explicit placeholders `<service from compose>`
  and `<container port>` instead of `web`/`80`.
- **"About":** "Hub version" comes first, "Private mode" last.

## v1.11.67 — 2026-10-01

- **Dry run with check boxes:** the button opens a window listing the
  checks (Docker and compose, stack description, images, ports, resources,
  healthcheck, stack on the host, site: DNS, from outside, host,
  certificate and nginx, nkt version), all ticked by default. Unticked ones
  are skipped and the log says "not checked: …". The choice is remembered
  on the pipeline (shared by admins); a real deployment always runs its
  own checks.

## v1.11.66 — 2026-10-01

- **The dry run checks more. Problems:** a `${VAR}` without a value in
  `.env`, the docker daemon not running, too little space or memory, 80/443
  held by something other than the site proxy, the name already in another
  nginx config or nginx not reading `conf.d`, an AAAA record not pointing at
  the host, DNS not pointing at the host and port 80 closed from outside,
  nkt on the host older than the hub. **Warnings:** `latest` images,
  services without a healthcheck, the stack already on the host from
  elsewhere or deployed by other pipelines too. **Info:** memory and space,
  the certificate: a valid one (days left) or a new issuance.
- A real deployment also checks the docker daemon on all hosts before the
  first one.

## v1.11.65 — 2026-10-01

- **certbot installs itself:** if the host lacks it, site setup installs the
  `certbot` package by a background host job before issuing the
  certificate, like the proxy (not needed with Caddy). If the install
  fails, a warning: a valid certificate on the host works without it. The
  "Sites" wizard says "certbot will be installed" instead of "install it in
  Packages", and the dry run shows it too.

## v1.11.64 — 2026-10-01

- **ufw on hosts:** a rule could not be added ("'/etc/ufw/user.rules' is
  not writable"): the nkt service runs in a systemd sandbox where
  `/etc/ufw` was not open. Now the ufw rule is added outside the sandbox
  (like config writes), and new installs open `/etc/ufw` in the service.
  This covers both "Firewall" and sites.
- **Site setup no longer stops at the firewall:** if 80/443 cannot be
  opened, the log warns and the certificate and proxy steps follow.
- **The dry run shows the host firewall:** off, 80/443 open, will be
  opened, or the rule cannot be written (then open it by hand).

## v1.11.63 — 2026-09-30

- **"Examples": seven verified stacks:** httpbin, Uptime Kuma, umami +
  PostgreSQL, n8n + PostgreSQL, Gitea + PostgreSQL, WordPress + MariaDB and
  Plausible (PostgreSQL + ClickHouse). Each was deployed on docker and
  checked by the service's answer; README and `pipeline.yaml` are in
  `examples/`. They show `files` (n8n, Plausible), `env_keys` (umami, n8n,
  Plausible), `images` (umami pinned at 3.4.0), `ports` with SSH open
  (Gitea), and a site behind HTTPS (WordPress).
- **A failed image pull names the cause:** "Docker Hub limited pulls
  (429)", "no access to the image", "no such tag" instead of "pull: code
  1"; the dry run also names the Docker Hub limit.

## v1.11.62 — 2026-09-30

- **`compose.env_keys`: secrets from .env for someone else's compose
  files:** if a project's file writes a secret as a value (`APP_SECRET:
  replace-me…`), `.env` does not override it; now the hub replaces the
  listed variables' values in the file copy with references to the
  pipeline `.env`. A variable missing from `.env` stops the deployment
  before it starts, and the dry run names it.
- **"Examples" instead of the httpbin button:** a list of ready pipelines
  with descriptions: httpbin and **umami + PostgreSQL** (two services,
  secrets through `env_keys`, a data volume, a `.env` template);
  `examples/umami` in the repository. Verified: umami comes up in ~80
  seconds with both services healthy.
- The help buttons in the pipeline editor are labelled with their sections.

## v1.11.61 — 2026-09-30

- Docs (English): dry-run checks (ports, architecture), causes of a failed `up` and the "Enabled" switch.

## v1.11.60 — 2026-09-30

- **A stack that did not come up says why:** the host appends the container
  states and the last log lines of the failed services, and the error names
  the cause: a port in use ("Port 127.0.0.1:8080 on the host is already in
  use"), an image for another architecture, an exited container, a failed
  healthcheck, instead of "code 1".
- **The dry run checks host ports in use** (except those the stack itself
  holds) and **the image architecture** against the host's: what used to
  fail the deployment although the dry run passed.
- **The pipeline's "Enabled" switch** has a hint: it is only about
  automatic deployments; a disabled pipeline is marked "manual only".

## v1.11.59 — 2026-09-30

- **YAML errors in the pipeline description are explained:** the line,
  its text and what is wrong: "key site already has the value
  hb.example.com, yet a nested block follows", an unknown key with the
  allowed ones, a tab, "a number is expected" and so on, instead of "did not
  find expected key".
- **Site port:** `port: auto` (or no `port`) takes the port from the image
  if it declares one; a `site.port` equal to the host port from
  `compose.ports` ("127.0.0.1:8080:80" with `port: 8080`) is an error with
  the hint "80 is needed"; the publication log lines are clearer and come
  after the heading.
- **Wrong certificate:** if a site answers with a certificate for another
  name (the proxy answers as another site), the HTTPS check says so, the
  site gets the "error" status, and "Sites" shows "wrong certificate" with
  the certificate's names.

## v1.11.58 — 2026-09-30

- **A host with an old nkt version:** deployments and dry runs there no
  longer fail with "unknown field": the hub repeats the request without the
  new fields and logs which checks do not work on that host (site port,
  hand edits of `.env`); update nkt on the host.
- **Site port:** a clear error when `site.port` is not set; the dry run
  suggests the right port ("the image listens on 80; set port: 80"); a
  warning when `compose.ports` publishes a different container port of the
  service.
- **No model-analysis bulb** in the job windows of "Deployments"
  (deployment, dry run, deletion, site, stack on a host).

## v1.11.57 — 2026-09-30

- **Help next to the section title:** a "?" icon in place of the former
  "ⓘ" shows the hint on hover and opens the section's help when clicked
  (a window with "Detach"). The button at the bottom of the sidebar is
  gone.
- **The site port is checked before the certificate:** `site.port` (and the
  port in the "Sites" wizard) is compared with the ports the image declares
  (`EXPOSE`) before installing the proxy and issuing the certificate; a
  wrong port (e.g. image `kennethreitz/httpbin` listens on 80 but 8080 is
  given) gives a clear error instead of a 502. A dry run counts it as a
  problem; on a 502 the log suggests checking the port.

## v1.11.56 — 2026-09-30

- Housekeeping: the Python cache (`__pycache__`) no longer gets into the repository.

## v1.11.55 — 2026-09-30

- **In-app help:** the "Help" button at the bottom of the sidebar opens
  the documentation section for the current page, in a window inside nkt,
  with "Detach" into a separate browser window and "In a new tab". The
  pipeline editor, "Access" and the "Sites" wizard have buttons straight
  to their sections.
- **The help site address** is in "About" (and in the help window): the
  project site by default or your own copy, e.g. on a network without
  internet; editing with a diff and history.
- Fixed in-docs links to sections whose Russian titles contain "й".

## v1.11.54 — 2026-09-30

- **Compose stack ports on 127.0.0.1 only (important):** a publication
  without an address (`8080:80`) listened on all addresses, and docker
  opens it bypassing ufw and firewalld. The hub now gives such
  publications the `compose.bind` address, `127.0.0.1` by default, **for
  existing pipelines too, from their next deployment**. A stack meant to be
  public without a proxy (mail, a game server) needs `bind: 0.0.0.0` or an
  explicit address in `compose.ports`. `bind_force: true` replaces addresses
  that are already set. The deployment and dry run logs show what happened
  to each port.

## v1.11.53 — 2026-09-30

- **`compose.ports` in the pipeline:** a service's port publications
  instead of those in the compose file; an empty list removes them (e.g.
  the `80:80` in `postmanlabs/httpbin`, so port 80 stays with the site
  proxy). No fork of someone else's file needed.

## v1.11.52 — 2026-09-30

- **`compose.images` in the pipeline:** ready images for services instead
  of `build:`, for someone else's compose file without a fork (e.g.
  `postmanlabs/httpbin` → `httpbin: kennethreitz/httpbin`). The hub sets
  the service's `image:` and drops `build:`; `{{nkt.tag}}` is allowed in
  the image. A service missing from the file is an error before the
  deployment.

## v1.11.51 — 2026-09-29

- Deleting a file on a host checks the path up front (absolute, no
  ".."), not only when leaving the sandbox, the same as writing (CodeQL
  go/path-injection alert #271).

## v1.11.50 — 2026-09-29

- **Deleting a compose pipeline is a job that cleans the hosts:** the
  pipeline's site, then `compose down` and the stack directory on each
  host, then the hub record. Without the "volumes" tick the directory is
  not wiped but moved to `/srv/compose/.nkt-removed` (data kept); volumes,
  images and the certificate are behind ticks, off by default. If it fails:
  "deletion unfinished" and "Retry deletion" with the same ticks.
- **Deleting a site is a job:** the proxy config, the service's 127.0.0.1
  publication and, if ticked, the certificate; if it fails, "Retry
  deletion".
- `manifest`, `helm` and `script` pipelines are still deleted from the hub
  only.

## v1.11.49 — 2026-09-29

- **A failed deployment is not retried** by polling and the registry every
  interval: the hub remembers the commit or tag it failed on and waits for
  a new one; the pipeline shows "waits for a new commit". The "Deploy"
  button works as before.
- **Stack `.env` history** in "Access": every change is a version
  (encrypted), differences by variable name only, values behind a button
  for administrators with an audit log entry, restoring a version. Saving
  a new `.env` first shows which names appear and disappear.
- **Rollback with `.env`:** a tick in "History" restores the `.env`
  version that deployment used.
- **A hand-edited `.env` on a host** is visible: the deployment log and the
  dry run warn that the file was edited after the last deployment and will
  be overwritten.

## v1.11.48 — 2026-09-29

- **A site in the pipeline:** in `action: compose`, a `site:` block
  (names, service, port, proxy) makes the hub set the site up after
  deploying the stack, the way the "Sites" wizard does: DNS and ports from
  outside, proxy, publishing on 127.0.0.1, certificate, config, HTTPS.
  Later deployments only check HTTPS and set it up again if the block
  changed. A site needs exactly one host; if it fails, the deployment
  still succeeds, with the reason in the log and on the site. A dry run
  shows what would happen to the site. The "Sites" tab marks such a site
  with its pipeline. A `site: name` string still means only an HTTPS
  check.
- **An "Example: httpbin" button** in the new pipeline window: the link to
  the example in the nkt repository and the stack and pipeline names; with
  hosts picked, the description is ready at once.
- **git missing on the hub:** the "Pipelines" tab shows a banner and an
  "Install git" button (a background job on the hub machine); the
  deployment error points to it.

## v1.11.47 — 2026-09-29

- **fail2ban on the hub, ban and unban on all hosts:** a banned address
  shows up in "Banned addresses" right away (and disappears after an
  unban): the hub re-polls the affected hosts when the job ends instead of
  waiting for the next timed poll.

## v1.11.46 — 2026-09-29

- **Dry run of a compose stack deployment**: a button in the "Deploy"
  window and in the pipeline editor (unsaved text included). It does
  everything a deployment would do except the changes. On each host:
  docker/podman and compose, which stack files would appear or change,
  what happens to `.env`, `compose config` on a copy of the stack, whether
  the images are in the registry. The result is a job with a log, with no
  entry in the deployment history.
- **A host check as soon as the host is picked**, in "Compose from a link"
  and in the "Sites" wizard: whether docker with compose is ready; where it
  is not, an "Install Docker" (or "Install compose") button runs a
  background host job.
- A stack deployment first checks docker and compose on all hosts: if one
  lacks them, it does not start and no host is touched.

## v1.11.45 — 2026-09-29

- **fail2ban, ban on all hosts:** the `nkt-manual` jail did not load: its
  filter had no `<HOST>` group, and fail2ban rejected it on reload ("No
  failure-id group"). The filter is fixed and rewrites itself on the next
  ban or setup if a host still has the old one.
- Rolling back a new config that failed validation on hosts where the
  directory is closed by the systemd sandbox ("read-only file system"): the
  file is now removed the same way it is written, outside the sandbox.

## v1.11.44 — 2026-09-29

- The httpbin example: the image is pinned to a version,
  `mccutchen/go-httpbin:2.25.0` from Docker Hub instead of `latest` from
  ghcr.io.

## v1.11.43 — 2026-09-29

- **An example compose stack deployment, httpbin** (`examples/httpbin`):
  go-httpbin on a ready image, a pipeline and the steps up to a site with
  a certificate; it deploys straight from a link to the compose file in
  the nkt repository.
- **A service with `build:` and no `image:`**: the hub stops the
  deployment before touching any host and explains that a ready image is
  needed (before, the host failed on the build attempt with an unclear
  error).

## v1.11.42 — 2026-09-29

- **Deployments: a compose stack from the repository** (`action: compose`):
  the compose file and the files it needs go to hosts one after another,
  with `pull` and `up --wait` (the next host starts only once the
  previous one's containers are up and healthy); the first failure stops
  the deployment. Podman when there is no Docker. Ready images only.
- **Compose from a link:** in the new pipeline window, paste a link to a
  compose file on GitHub, GitLab or Codeberg/Gitea, pick hosts, and the
  description is ready.
- **The stack's `.env`** in the pipeline's "Access": encrypted on the hub,
  0600 on the host, kept out of the history and logs.
- **"Sites" tab:** a domain on a host with DNS and 80/443 checks from
  outside (from the hub), a proxy choice (nginx, HAProxy, Caddy; what is
  installed and running is shown; with none, nginx is installed), a
  target that is either a compose stack service (published on 127.0.0.1
  only) or `address:port`, a Let's Encrypt certificate, a proxy
  configuration with checks and history, and an HTTPS check from outside.
- A pipeline ref naming a tag: when no such branch exists but the tag
  does, the tag is used.

## v1.11.41 — 2026-09-29

- **AI answer:** the “Generated by …” line shows only the model name,
  without the provider and address; in the reader's language; a stored
  answer shows the model that produced it, not the current one.
- **“Show request” shows the whole request:** to whom (provider, model,
  address, wait time), the instruction (default or edited), the message
  as sent to the model, a “what was replaced” table (admins only) and a
  “copy the request” button. The request is stored with the answer; the
  same for the resource map architecture review and its history.
- Address check: in the model request the facts are labelled “What is
  known about the address”, and the address is not repeated.

## v1.11.40 — 2026-09-29

- **A local model with an “…/v1” address works.** An address like
  `http://server:8080/v1` (llama.cpp, LM Studio, OpenRouter) no longer
  turns into `…/v1/v1/…`, where “Get models” and “Test” answered 404
  “File Not Found”. A provider error now names the request address.
- “Test” with an empty model field said “the address must start with
  http://”; now it says the model is missing.
- **Alerts:** a third settings column, “hide”: the kind is recorded but
  not shown in the log and not counted as unread. The log gets filters by
  kind and host, a text search over the whole log and a “show hidden”
  checkbox; the filter is remembered in the browser.

## v1.11.39 — 2026-09-29

- **The AI model comes from the provider's list.** In “About → Model
  analysis” a “Get models” button next to the model field asks the
  provider (Anthropic, OpenAI, Ollama, vLLM, LM Studio) for its list using
  the address and key currently in the form. The list is searchable, shows
  the release date or model size, newest first; embedding, speech and
  image models are hidden (“show all” brings them back). A model missing
  from the list gets a mark; after picking one you are offered to “Test”
  it right away. Typing a name by hand still works. The list does not use
  the daily limit.

## v1.11.38 — 2026-09-29

- **Hub export carries everything.** The file (format version 4) now
  includes deployment pipelines with their revision history, secrets and
  the same webhook address (webhooks in GitHub/GitLab keep working),
  fail2ban templates with version history, nkt-edge settings and every
  edited AI instruction (“configuration help” and the new “address check”
  used to be lost). With a checkbox, web interface user accounts too
  (logins, roles, password hashes). Every secret is re-encrypted with the
  receiving hub's key. Version 1 to 3 files import as before.
- **Import goes through a plan.** The window shows what the file
  contains by section and what already exists on the hub; every match
  gets “skip” or “replace” (and “all” per section). Replacing adds a new
  version to the history (you can roll back). After the import comes a
  report: added, replaced, skipped, errors.
- Fixed: importing the same file again duplicated hosts; now a host with
  a taken name is skipped or replaced as chosen.

## v1.11.37 — 2026-09-29

- **fail2ban: exceptions (ignoreip) in plain sight.** A new card shows
  the common `[DEFAULT] ignoreip` list with the hub address pinned and
  the effective list of every jail, common or own. The common list is
  edited right there: a diff of every file, a `fail2ban-client -t` check,
  version history, an “add my address” button.
- An `ignoreip` edit in “Configs” is no longer lost: after writing or
  rolling back a fail2ban file the hub protection file is rebuilt (before,
  it overrode the edit until “Set up” was pressed).

## v1.11.36 — 2026-09-29

- **fail2ban gets its own host section, right below “Firewall”.** State
  and version, running jails (where they read from, rules, failures and
  bans), banned addresses with ban times: unban per row, with checkboxes
  or all at once, and a manual ban into the `nkt-manual` jail for a
  chosen time. A Ban/Unban/Found event log over 1, 3 or 7 days from
  `fail2ban.log` (with rotations) or journald, with search and filters.
- **Editing jails in a window with a form, a diff and history.** nkt
  writes its own `jail.d/nkt-<jail>.local` on top of `jail.conf`; before
  writing, `fail2ban-client -t` runs and a configuration with errors is
  rolled back. Jails are enabled and disabled the same way. fail2ban
  files in “Configs” are now checked with `fail2ban-client -t` too.
- **Jail templates:** sshd, nginx (auth, bots, limit_req), HAProxy,
  Postfix, Dovecot, recidive, marked by whether the program is on the
  host; applying goes through a diff of every file. Custom templates with
  a filter, a `fail2ban-regex` test against a host log and version
  history are stored on the hub.
- **Installation with a button**, as a package in the standard job
  window, followed by setup: the hub's address in `ignoreip`, the manual
  bans jail, sshd via journald where there is no log file (Debian 12+).
- **The hub never bans itself:** it learns its external address as the
  host sees it (`SSH_CONNECTION`) and passes it to the host, which keeps
  it in `[DEFAULT] ignoreip`. Banning the hub's address or your own is
  refused.
- **Findings:** SSH exposed without fail2ban, fail2ban not running, no
  sshd jail, a jail without logs, the hub not in `ignoreip`.
- **A “fail2ban” section on the hub:** where it is installed and how many
  are banned, which addresses are banned and where, banning and unbanning
  on all hosts as a job with a per-host log, custom templates. The host
  list gets a “Banned” column.
- **Alerts about new bans** and **address checks:** every external IP in
  an alert gets its own bulb, an AI review with its own instruction (bans
  and logs of all hosts, reverse DNS), and a “Ban on all hosts” button in
  the answer window, available even without AI configured.
- Fixed: an edited AI instruction for configuration help was not saved.

## v1.11.35 — 2026-09-28

- **nkt-edge:** the `EDGE_PROXY_ADDR` value is no longer written to the
  service log, neither on an error nor at startup — a string from the
  environment with line breaks could forge neighboring entries (gosec
  "Log injection via taint analysis" warnings).

## v1.11.34 — 2026-09-28

- **Deleting in "Containers & VMs" — by checkboxes and without repeats.**
  Docker and Podman containers, LXD instances and snapshots, libvirt
  machines, container images, machine images and disk files, LXD networks
  and images and Kubernetes objects can be selected and deleted at once.
  Potentially long deletions (containers, instances, snapshots, machines,
  container images, Kubernetes objects) run as a background job with a
  log: while an object is being deleted its row is locked — even after a
  page reload — and clicking again opens the same job. Afterwards the host
  is rescanned and the tables are rebuilt, related ones included (delete a
  machine with its disks and the disk list refreshes too). Quick deletions
  (LXD networks and images, machine images and templates, backups) happen
  right away, with the buttons locked meanwhile.
- **"Services":** no more chips above the table — it lists every installed
  service, running ones on top, stopped and failed ones below with a
  "start" button. Services that aren't installed are not shown: install
  them in "Packages".
- **"Configs":** the "File saved and configuration reloaded" message no
  longer stays when you switch to another file.

## v1.11.33 — 2026-09-28

- **Uploads to "Disks → Files" with a plan and a diff.** Before writing —
  a "What will change" window: new, changed (text files get a "on the host
  → uploaded" diff), identical (not uploaded) and protected files, each
  with a checkbox. An upload deletes nothing on the host.
- **A folder's protected files.** Server settings and data — `.env`,
  `wp-config.php`, `*.local.*`, the `uploads/`, `storage/`, `media/`,
  `data/` folders and others — are not overwritten by an upload by
  default; the list is edited with a diff and history, and overwriting
  takes an explicit checkbox.
- **Upload history and rollback.** Every upload is a record with its
  author, comment and contents; previous versions of replaced files are
  kept, and "Roll back" restores them as a job and removes what was added.
  Any file has a "Version history" with a diff and rollback.
- **History storage with limits.** 200 MB of large files per upload (text
  files always), 1 GB total, 30 days; beyond that the oldest is evicted.
  Manual cleanup: a version, a file's whole history, an upload, everything
  older than a chosen age. From 80% full — a finding in "Findings" and a
  hub alert.

## v1.11.32 — 2026-09-28

- **"Update all" no longer starts updates twice.** While updates run, the
  button doesn't count hosts whose installation is already running or
  queued ("updating: N" next to it). Unreachable hosts are skipped, and
  ones that failed last time are updated only with the "retry failed"
  checkbox in the confirmation window — which also shows who gets updated,
  who doesn't and why. While updates run, the host list refreshes every
  few seconds.
- **Editing files in "Disks" works as in "Configs".** An edit comment, a
  diff before writing and a "Version history" tab: who changed what, when
  and why, a diff of any version against the current file, rollback. If
  the file is a configuration of a known service (e.g. a compose file in
  `/srv`), it is written with the service's check and a rollback on error,
  and the history is shared with "Configs".

## v1.11.31 — 2026-09-27

- **nkt-edge: certbot issues the certificate during installation.**
  Instead of issuing "on the first request", the install job installs
  certbot and issues a Let's Encrypt certificate in standalone mode (no
  nginx needed). If port 80 is held by a service (e.g. nginx), certbot
  stops it for a few seconds during issuance and renewal. `certbot.timer`
  renews it, and edge picks up the new certificate by itself without a
  restart; it is also visible on the host's "Certificates" page.
- **Name ↔ IP check.** The webhook name is taken from the host address in
  the hub; the "check the name" button and the job itself compare the A
  record with the VPS addresses. On a mismatch the installation stops with
  an explanation instead of failing at certificate issuance.
- **A check at the end of installation:** the hub requests
  `https://name/healthz` the way GitHub will and logs the result.
- A stray nkt-edge instance (started by hand, left from an earlier
  install) holding the ports is now found before installing — with its
  PID and how to stop it. The nkt-edge service runs as the `nkt-edge`
  system user; "Remove from VPS" removes it and the certificate too.
- **"Services": a "Ports" column.** Every service shows the sockets it
  listens on — now you can see who holds 80 or 443.
- **"Other services"** no longer hide another program on a port from the
  nginx config: a socket counts as described only if nginx itself
  (haproxy, Caddy, containers) holds it. Before, e.g. nkt-edge on 443 with
  nginx installed showed only as port 8444.

## v1.11.30 — 2026-09-27

- **nkt-edge on a VPS that already runs a web server.** If 443 was taken
  by nginx or Caddy, edge crashed and restarted in a loop while the hub
  showed only "EOF". The install window now has a **proxy port**: edge
  takes webhooks over HTTP on `127.0.0.1:port`, and your server forwards
  `/hooks/` to it (ready nginx and Caddy snippets are in the install log).
  The rate limit and "GitHub addresses only" work behind the proxy using
  the address from `X-Real-IP`.
- **Edge installation checks the ports beforehand** and names the program
  holding 443 or 8444; a taken 80 is only a warning (the certificate is
  issued through 443). After starting, the job makes sure the service
  isn't restarting in a loop and shows its log otherwise.
- **A clear connection error:** instead of "EOF" — "edge accepts the
  connection and closes it right away", with a hint where to look.
- **"Remove from VPS"** on the nkt-edge card — a job that removes edge
  from the VPS completely (service, program, settings, certificates, the
  ufw rule for 8444) and forgets it in the hub.
- nkt-edge binds the webhook ports before the tunnel port: with a port
  taken, the service exits right away with an explanation.

## v1.11.29 — 2026-09-27

- **All documentation is on the site.** Everything from README, HUB.md and
  DEVELOPMENT.md has moved to the [site](https://piqab.github.io/nkt/en/)
  and is now in English too; the menu has "Installation", "Hub",
  "Deployments (CI/CD)", "Reference" and "Development" sections. The
  README is short now: what it is, a quick start and links; HUB.md and
  DEVELOPMENT.md point to the site pages.
- **New pages:** installing the hub (systemd, Docker Compose, Kubernetes,
  removal), "Ports and access" (what to expose, proxies, an SSH tunnel with
  the 8446 forward port), hub hosts, updates and the vulnerability
  database, the package cache, nkt-edge (layout, security model, install,
  checks, an "if it doesn't work" table), a reference of every `NKT_*` and
  `EDGE_*` variable with defaults, security, API, limitations,
  troubleshooting.
- **Deployments:** every pipeline field, GitHub, Gitea/Forgejo, GitLab and
  nkt webhook signatures, polling, registry, rollback and an "if nothing
  deploys" table. The "Deployments" page on the site opens again — the
  `{{nkt.tag}}` substitution used to break it.
- **CI/CD examples:** `examples/hello-app` gains GitLab CI
  (`.gitlab-ci.yml`), Gitea/Forgejo Actions (`.gitea/workflows/build.yml`),
  a signed webhook call script `scripts/nkt-hook.sh` (the GitHub workflow
  uses it too) and a no-webhook variant where the hub watches the image
  tags in the registry itself. Every file of the example is checked by
  tests, the signing script with a real request.
- New screenshots: deployments, the webhook via nkt-edge, Helm, port
  forwarding.

## v1.11.28 — 2026-09-27

- **Installing nkt-edge crashed the hub.** Uploading the program to the VPS
  called a missing progress handler, the hub crashed and after the restart
  resumed the same job — and crashed again. Fixed: the upload progress
  goes into the job log.
- **Jobs can no longer crash the service.** An internal runner error (a
  panic) now fails the job with an entry in the service log instead of
  stopping the hub or host.
- **A limit on resuming after restarts.** If the service restarted in the
  middle of a job more than three times, the job is interrupted instead of
  resuming in a loop.
- **The nkt-edge log:** values from the request are additionally stripped
  of newlines (a CodeQL warning).

## v1.11.27 — 2026-09-27

- **Helm:** the tab got a namespace selector — the same shared filter as in
  the other cluster object sections.
- **The nkt-edge tunnel without disabling TLS verification.** The hub
  trusts exactly its edge's tunnel certificate — it goes in as the only
  root of the check. When installing from the hub the certificate is
  fetched over SSH; for a manual setup it is pasted into the window
  (`sudo cat /var/lib/nkt-edge/tunnel/tunnel.crt`). There is no more
  trust on first connection. An edge installed by version 1.11.24
  recreates its certificate on restart — reinstall it from the hub or
  paste the new certificate into "Configure manually".
- **The nkt-edge log** is written as fields (`log/slog`): values from the
  request are escaped, a fake log line cannot be planted through the
  path.
- **Helm values and source files** are named after validated namespace and
  release names (DNS-1123) — the path cannot leave nkt's Helm directory.
- **Port forward:** an address without the trailing slash gets a 404 with
  a hint instead of a redirect (the UI links have the slash anyway).
- **The `examples/hello-app` example:** a manifest with a `securityContext`
  (non-root, no privilege escalation, all capabilities dropped, read-only
  root filesystem, seccomp) and a CPU limit — trivy is clean on the
  example.

## v1.11.26 — 2026-09-27

- **The `examples/hello-app` deployment example.** A small Python
  application with tests, a Dockerfile and a GitHub Actions workflow
  (tests, the image into GHCR, a signed hub webhook with the image tag) —
  and three ready deployment variants: a manifest into Kubernetes, a Helm
  release on the generic onechart chart, a Docker Compose host through a
  hub script. A step-by-step guide is in the example's README (ru and
  en); nkt's tests check the example files with the same checks the hub
  uses.
- **Hub scripts:** blocks (a compose file, a file) now get the script's
  variables (`param`, `set`) substituted — e.g. `${TAG}` in the image
  name. Other `${…}` stay as they are: that is compose's own syntax.

## v1.11.25 — 2026-09-27

- **Port forward to the browser — on a separate address.** The pod's
  application no longer opens sandboxed under the nkt address but on its
  own port (8446 by default, `NKT_FORWARD_ADDR`; behind a reverse proxy —
  `NKT_FORWARD_PUBLIC_URL`) — it gets its own origin: module scripts
  (Vite, React, Vue), `localStorage` and the app's cookies (under the
  forward path) work. The nkt session is not passed to the application
  and cannot be overwritten by it. The hub keeps such an address itself
  and hands the request to the host; port 8446 is published in the Docker
  Compose and Kubernetes manifests.
- **Cross-site request protection.** The nkt and hub API accept changing
  requests only from their own address (`Sec-Fetch-Site`, `Origin`) — a
  page on a neighbouring port of the same host cannot change anything on
  behalf of a logged-in administrator.
- **The forward window** lists the links already open for this pod or
  service: open, copy, close (the kubectl process stops and the link
  stops working).
- **Helm: release values.** When no values were set at install time the
  window says so instead of showing emptiness; "All values"
  (`helm get values --all`) and "Chart default values"
  (`helm show values`) buttons with "To the draft".

## v1.11.24 — 2026-09-27

- **nkt-edge — webhooks without exposing the hub.** A separate small
  program (about 8 MB) for a VPS: a Let's Encrypt certificate, it accepts
  only `POST /hooks/{id}` (body up to 1 MB, a rate limit, optionally
  GitHub addresses only) and hands the webhook to the hub over a tunnel
  the hub itself keeps to it. The hub may sit behind NAT with no open
  ports; only the webhook is reachable through the tunnel, and edge holds
  no database, no secrets and no access to hosts — the hub checks the
  signature.
- The tunnel is TLS 1.3 with a pinned edge certificate fingerprint and a
  token; the hub reconnects on its own.
- **Installing from the hub:** "Deployments" → nkt-edge → "Install on a
  host" — the job installs the program for the host's architecture and a
  least-privilege service, opens the ports in ufw, pins the fingerprint
  and connects the hub. The webhook address via edge appears in the
  pipeline's "Webhook" window. Manual installation is there too:
  `deploy/nkt-edge.service`, `deploy/edge.env.example`, the
  `nkt-edge-linux-*` binaries in the release, `make edge`.

## v1.11.23 — 2026-09-27

- **Hub: deployments from Git.** A new "Deployments" section: a pipeline
  takes a repository and deploys it as a manifest into clusters
  (`kubectl apply`), a Helm release (values from Git, the image tag into
  `tag_key`) or a hub script (`git pull`, `docker compose up`, migrations —
  parameters `TAG`, `COMMIT`, `REF`). Manifests get `{{nkt.tag}}`,
  `{{nkt.commit}}`, `{{nkt.ref}}` substituted. Images are built by your CI
  or by you — nkt deploys what is ready.
- **When:** the "Deploy" button (a branch or tag); a **webhook** from
  GitHub, Gitea/Forgejo, GitLab or a CI step — signed only, a repeated
  delivery is rejected, the webhook chooses nothing itself; repository
  **polling** (`poll`); **registry watching** (`registry`) — a new image
  tag is deployed on its own (GHCR, Docker Hub, GitLab, Harbor — the token
  is obtained through the standard challenge).
- The pipeline description is YAML with validation, diff-based editing
  and a revision history. Access to a private repository (token or key)
  and registry is kept encrypted on the hub and never shown; the webhook
  secret is shown to an administrator with an audit log entry.
- Every deployment is a hub job with a log; "History" shows what, the
  trigger and the outcome; "Roll back" deploys an earlier successful
  commit. Polling and registry switch on after the first deployment by
  the button.

## v1.11.22 — 2026-09-27

- **Hub: Kubernetes findings across all clusters.** The "Clusters" section
  has a card with Kubernetes findings from every control plane at once
  (polled in parallel), by cluster and severity, each with an AI bulb.
- **A Helm release into several clusters.** The "Helm to clusters" button:
  chart, version, release, namespace and values (with block mode) — and
  the clusters. A hub job installs the release on each control plane in
  turn, with each job's log; an error in one cluster does not stop the
  others, and the outcome lists the failed ones.
- **Picking clusters by group.** Manifests and Helm have a quick pick:
  every ready cluster or the clusters of one host group.

## v1.11.21 — 2026-09-27

- For developers: the job cancellation test sometimes hung in a full
  `go test ./...` run — the "job started" signal was lost when the runner
  got there before the test. It did not affect nkt itself.

## v1.11.20 — 2026-09-27

- **Kubernetes upgrades.** The host's Kubernetes card has "Upgrade": the
  current version and a choice of minor version (k3s — the update.k3s.io
  channels, kubeadm — at most the next minor, as kubeadm requires). The
  node is upgraded by a job: k3s gets the chosen branch's binary (checksum
  verified) and a service restart, keeping its install flags; kubeadm
  gets the pkgs.k8s.io branch, `kubeadm upgrade apply` on the control
  plane (`upgrade node` on the rest), kubelet and kubectl.
- **A hub cluster as a whole.** A cluster in the "Clusters" section has
  "Upgrade": a hub job walks the nodes, control planes first; on each —
  cordon and drain, the upgrade, waiting for Ready, uncordon (a single
  node skips draining). It stops at the first error, "continue" resumes
  from the same node. Downgrades are refused.

## v1.11.19 — 2026-09-27

- **Kubernetes in "Load".** On a control plane the usage collector takes
  `kubectl top pods` (needs metrics-server, k3s ships it), and pod CPU and
  memory build up a history like containers and machines. "Load" has a
  "Kubernetes" source: charts, top pods and the heatmap.
- **Pod restart alerts.** A new finding: a pod restarted within the last
  hour (high severity). Together with NotReady and CrashLoopBackOff it
  arrives as the hub's "problems" alert; after an hour without restarts
  the finding goes away and the hub records "resolved".

## v1.11.18 — 2026-09-27

- **Kubernetes: a pod's or service's application in the browser.** The pod
  and service menus have "Open in the browser": a port from the object's
  spec, `kubectl port-forward` on the host and the nkt proxy. The
  application opens in a new tab, through the hub too, with no Ingress or
  NodePort.
- The link is one-off (a random token), lives while it is used and closes
  after 30 minutes idle; open forwards are listed above the cluster
  objects with a "close" button. The page opens sandboxed with no access
  to the nkt session; every forward is recorded in the audit log.
  Applications that reference their files from the site root
  (`/static/…`) may open only partially.

## v1.11.17 — 2026-09-27

- **Vulnerabilities of Kubernetes pod images.** On a control plane the
  vulnerability check (both the full one and "images only") scans the
  images of every pod in the cluster. The image comes from the node's
  containerd (the k3s or kubeadm socket, namespace `k8s.io`), or straight
  from the registry when it is not there. The "source" column shows the
  image and the pods it runs in; an image already scanned as a Docker or
  Podman image is not checked twice.

## v1.11.16 — 2026-09-27

- **Kubernetes: access (RBAC).** A new tab: ServiceAccounts, Roles,
  RoleBindings, ClusterRoles, ClusterRoleBindings. A ServiceAccount shows
  "who can do what": every role bound to it in its namespace and
  cluster-wide; a binding to `cluster-admin` is highlighted. Roles show
  their rules briefly ("resources: verbs"), bindings the role and whom it
  is granted to.
- **NetworkPolicy** in the "Network" section: which pods it covers, types,
  the number of ingress and egress rules.
- **HPA** in Workloads: target, min/max, replicas "now → desired", metrics
  "now/target"; one stuck at its maximum is highlighted. The "Bounds"
  action changes min and max; YAML and block mode work as for other
  objects.

## v1.11.15 — 2026-09-27

- **Kubernetes: new cluster hygiene findings** (system namespaces `kube-*`
  are not checked):
  - containers without `limits.memory` — per Deployment or StatefulSet,
    not per pod;
  - images without a version or tagged `latest`;
  - a ServiceAccount (high severity) or a user bound to `cluster-admin`
    through a ClusterRoleBinding;
  - a namespace with pods but not a single NetworkPolicy.
- "New object" has a default-deny ingress NetworkPolicy template.

## v1.11.14 — 2026-09-27

- **Block mode in the Kubernetes YAML editors** — like the nginx, compose
  and libvirt configs. A "Text / Blocks" switch in the object YAML, "New
  object", Helm values and hub manifest windows. Blocks are the
  manifest's objects (between `---`), and inside them containers and init
  containers, volumes, Service ports, Ingress rules, ConfigMap keys; Helm
  values show their top-level keys.
- Clicking a block opens its text; "To the draft" replaces the block,
  "Delete" removes it. "+ container", "+ port", "+ rule", "+ key" insert
  a snippet with the right indentation, "+ Object" appends an object from
  a template after `---`. All of this changes the draft only: writing is
  the usual "Save", through the diff and `kubectl diff`.

## v1.11.13 — 2026-09-27

- **Hub: the first-column icon shows whether the host is reachable.**
  Green — the host answered the last poll, red — unreachable (the tooltip
  says when it last answered), grey — not polled yet. Before, the green
  check only meant "nkt is installed" and stayed green for an unreachable
  host. Nested machines too.
- **An unreachable host with no data no longer shows "no problems"** — it
  shows "no data". When data from an earlier successful poll exists, the
  finding counts are shown dimmed, marked "unreachable (data from …)".

## v1.11.12 — 2026-09-27

- **Hub: one YAML into several clusters.** The "Clusters" section has a
  "Manifests" card: a manifest (several objects separated by `---` are
  fine) and a choice of clusters. "Save" shows the text diff against the
  previous revision and `kubectl diff` for each cluster separately;
  writing runs `kubectl apply` on the first control plane of each, with
  the outcome per cluster (what was applied, where it failed).
- Manifests are kept on the hub with history: every application is a
  revision with the author, note and per-cluster outcome; a revision has
  a diff with the current one and "to the editor" to apply the earlier
  variant again (the rollback goes through the same diffs). In the
  clusters the object versions also enter the node's history
  (`k8s://…`), noting which hub manifest and who.

## v1.11.11 — 2026-09-27

- **Helm** — a new section in the cluster objects. Releases (with the
  shared namespace filter): chart, app version, status, revision.
  Actions: revision history and rollback to any of them, "values and
  upgrade" — the release's current values are edited in a window with a
  diff and go to `helm upgrade`, release uninstall. "Install chart" — a
  repository already added or a new one (or an `oci://` address), chart,
  version, release, namespace and values.
- Everything that changes the cluster runs as a background host job with
  the standard log window (`helm upgrade --install --wait`, `rollback`,
  `uninstall`), and the audit log records who did what. Viewing a
  release's values is audited too: they may contain passwords.
- No helm on the host — the "Install Helm" button puts the official
  archive into `/usr/local/bin` as a job. nkt keeps the Helm settings
  (repositories, cache) in its data directory; the values of a release
  installed from nkt are kept there too (0600) for the next upgrade.

## v1.11.10 — 2026-09-27

- **Kubernetes: findings.** On a control plane the scan takes a cluster
  summary, and "Findings" gets: a pod in CrashLoopBackOff/ImagePullBackOff,
  a pod Pending for more than 15 minutes, a NotReady node, a Deployment or
  StatefulSet missing replicas (all of them — high severity), a PVC
  Pending for more than 15 minutes, an expiring (under 30 days) or
  expired API server certificate, pods with privileged or hostNetwork,
  and NodePort and LoadBalancer ports open past the firewall: kube-proxy
  publishes them with nat rules, like Docker, and a ufw deny does not
  close them. Every finding has an AI bulb, like the others.
- **Kubernetes on the resource map:** Ingress → Service → pods → cluster
  node → the host machine the node runs on (by name or address). A
  service with no pods under its selector and an Ingress pointing at a
  missing service are highlighted.
- **CPU and memory** in the pod and node tables — from `kubectl top` when
  the cluster has metrics-server (k3s ships it by default).
- **An AI bulb on Warning events** in the "Events" section: what it means
  and what to do.

## v1.11.9 — 2026-09-27

- **Kubernetes: YAML with diff and history.** The row menu has "YAML":
  the object in an editor without service fields (managedFields,
  resourceVersion, status). Before saving the window shows two diffs — a
  text one and `kubectl diff` from the cluster (what will really change,
  defaults included); saving runs `kubectl apply`. Every edit is a
  version in the history (`k8s://namespace/kind/name`) with a diff
  against the current state and rollback, like configuration files and
  LXD.
- **"New object"** above the sections — a manifest from a template
  (Deployment + Service, Ingress, ConfigMap, CronJob or empty) with a
  name and namespace choice, the same cluster diff before saving; several
  objects separated by `---` are fine.
- Editing an object accepts a manifest of that object only (kind, name,
  namespace), and if the object changed while you were editing, the save
  is rejected. Secret YAML is not shown and never enters the history —
  values only via "reveal" with audit.

## v1.11.8 — 2026-09-27

- **Kubernetes: object actions.** Every cluster object row has an actions
  menu. For everyone — "Describe" (`kubectl describe` with events at the
  end). For an administrator: pods — logs (tail, follow, previous run,
  container choice) and a `kubectl exec` console, deletion; Deployments
  and StatefulSets — scaling, restart (`rollout restart`), rollout
  history and rollback to a revision; DaemonSets — restart and rollback;
  CronJobs — "run now", suspend and resume; nodes — cordon/uncordon and
  drain as a background job; namespaces — creation and deletion; the
  other kinds, Custom Resources included, can be deleted.
- Every action and every pod console login is recorded in the host audit
  log. The object's name and namespace are taken from the cluster
  listing — the request is only compared against them; deletion,
  rollback, 0 replicas and drain ask for confirmation.

## v1.11.7 — 2026-09-27

- **Kubernetes: cluster objects.** On a control plane the Kubernetes tab
  got sections: Workloads (Deployments, StatefulSets, DaemonSets, Jobs,
  CronJobs), pods, network (Services, Ingress), configuration (ConfigMaps,
  Secrets), storage (PVC, PV, StorageClass), nodes, namespaces and events.
  Every row has the key columns of its kind and a state color: replica
  readiness, pod phase, PVC status, node Ready, event type.
- **Custom Resources** — pick a kind from the cluster's CRDs; columns come
  from its own `additionalPrinterColumns`, state from the Ready condition.
- **Namespace filter** — in every section, shared by all and remembered;
  it does not apply to cluster-scoped kinds (nodes, PV, StorageClass).
  Plus a search by name and fields.
- **Secrets**: the list shows key names only; values come from the
  "reveal" button for an administrator and are recorded in the audit log.
  ConfigMaps — via the "data" button.
- Object actions, YAML with a diff, Helm and YAML from the hub are planned
  (TODO.md).

## v1.11.6 — 2026-09-27

- **The Android app plan is in TODO.md.** Today's assessment: the app
  builds and its models parse the current API, but it has none of the
  1.10–1.11 features. Five stages to parity with the web UI: the base
  (languages, jobs, APK in CI, emulator), containers and machines, host
  system, hub level, machine screen. Also deferred items from discussions:
  RDP via Guacamole, the machine console and screen size, hub scan
  vulnerabilities on the map.

## v1.11.5 — 2026-09-25

- **The AI answer window no longer opens empty.**
  - The program help bulb in "Configs" shows a saved answer right away.
    Before, an empty question field opened instead.
  - "Ask another question" opens the field with a list of earlier
    questions: a click shows that question's saved answer without a new
    model request.
  - A category bulb also lights up when answers to questions about it
    exist.
- **An answer without sections** — no "##" headings — is shown as plain
  text. **An empty answer** is shown as a message with "ask again" and
  "ask another question". The hub no longer returns `sections: null`,
  which crashed the window.

## v1.11.4 — 2026-09-25

- **Code scanning: the last three findings are closed.** A string from the
  request no longer reaches a command or a path — only the inventory or
  on-disk value it matched:
  - the container and machine console takes the object name from the
    inventory snapshot, the program is a constant, and the user for
    `docker exec -u` is passed as an environment variable to a fixed
    script;
  - starting a container takes the name from the inventory; removing snap
    and flatpak packages takes names from the installed list (an unknown
    name is an error);
  - the backup list and the Podman fixtures in demo mode use directories
    and files from the disk listing.
  Checked with a local CodeQL run of the same rule set as CI: nothing new,
  only the long-dismissed places remain.

## v1.11.3 — 2026-09-25

- **The site screenshots were retaken in both languages.** The "Libvirt"
  tab, usage with the source picker, availability with "+ target" and
  machine targets, the resource map with machines and networks. New
  screens: LXD with networks, images and pools, the LXD configuration
  window and the job window — they are placed in the guide.
- **Demo mode** fills load history for Podman, LXD and libvirt, not only
  Docker: the source picker on "Usage" shows data in fixtures too.
- **The screenshot script** knows the "Libvirt" tab and the new screens and
  removes the synthetic metrics banner. DEVELOPMENT.md explains when the
  stand needs a fresh database and where the job for the screenshot comes
  from.

## v1.11.2 — 2026-09-25

- **The documentation caught up with the code.** README in both languages:
  rewrote the resource map, availability and usage, management (LXD,
  libvirt, jobs, firewalld, Caddy), the API table (by group, with jobs,
  backups, LXD, guests, the screen) and the limitations (dropped the wrong
  "only nginx and haproxy" and "only ufw", added the limits of guests,
  SPICE and the serial console); a license section linking
  THIRD_PARTY_NOTICES.
- **FEATURES and the site's features page** — everything from 1.10.x: LXD,
  the machine screen, guest passwords, jobs, machine load, availability
  and vulnerabilities, machines on the map, window size.
- **Every environment variable is documented:** Caddy and config
  directories, `NKT_CERTBOT_EMAIL`, `NKT_TERMINAL_USER`, the hub tunnel
  variables — in `deploy/nkt.env.example`, the live test variables — in
  DEVELOPMENT.md. The unused `NKT_DEV_PROXY_UI` was removed.

## v1.11.1 — 2026-09-25

- **Code scanning review.**
  - The libvirt machine password hash for cloud-init is bcrypt instead of
    SHA-512-crypt.
  - The password is no longer a field of the shared machine description:
    it exists only in the incoming request and can never reach templates
    or job parameters.
  - The backup path check is `Clean` plus a directory prefix; the backup
    kind comes from the list of constants.
  - The LXD configuration editor escapes a backslash in a value and every
    special character of a key.
  - A machine name is stripped of line breaks before it goes to the log.
- **A guest password** is now 8 to 72 bytes: that is the bcrypt limit.
- **CodeQL skips the third-party spice-html5 and the UI build.** The
  spice-html5 files ship unmodified under the LGPL, and the build is
  checked through its sources in `web/src`.

## v1.11.0 — 2026-09-25

- Minor version: 1.10.x brought LXD on par with Docker and Libvirt (backup,
  snapshots, configuration, ports, networks, images), the SPICE machine
  screen, long operations as background jobs, guest passwords, load,
  availability and vulnerabilities of machines and containers, machines
  on the resource map and resizable windows — enough changes for a new
  line. No code in this release, only the number.

## v1.10.123 — 2026-09-25

- **The libvirt machine console shows "login:" right away.** On connect nkt
  presses Enter itself — before, the screen stayed empty after "Connected
  to domain" until you pressed Enter by hand.
- **Windows resize with the corner.** The antd window wrapper disabled
  clicks (`pointer-events: none`), so the bottom-right corner did not
  drag — only the "maximize" button worked. The corner is a bit larger.

## v1.10.122 — 2026-09-25

- **Fixed the 32-bit ARM build.** A constant in the demo load metrics did
  not fit into int, and the linux/arm release build failed.

## v1.10.121 — 2026-09-25

- **Machines on the resource map.** An nginx/HAProxy/Caddy backend that
  points at a libvirt machine's or an LXD instance's address is linked to
  it — you see which site lives on which machine. Machines are linked to
  their networks (a libvirt bridge, an LXD network); forwarded LXD ports
  are an entry from the host into the instance, like published container
  ports.
- **Machine node details:** address, ping (latency and 24h availability),
  current CPU and memory, the vulnerabilities of packages inside by
  severity. No ping reply turns the node red, critical vulnerabilities
  turn it yellow. The "Networks" column is now shared by Docker, LXD and
  libvirt.
- **Fixed:** an LXD instance's addresses included 127.0.0.1 from the lo
  interface — the availability ping could go to the host's loopback.

## v1.10.120 — 2026-09-25

- **Installs and upgrades run as jobs.** Installing and removing apt,
  snap and flatpak packages, the system upgrade, installing engines (LXD,
  Podman), btop, tmux, ufw and firewalld, and downloading LXD images now
  run as a host background job: the standard job log window opens right
  away with percentages (apt's come from its status), the job shows in
  "Jobs", closing the window stops nothing. Through the hub — the same.
- **The system upgrade as a job** runs with `-y` and keeps local
  configuration files: nobody can answer prompts in the background.
- **Compatibility.** An older host does not know these jobs — the UI falls
  back to the previous live output by itself. Installing dbus still uses
  live output: jobs cannot start without dbus.

## v1.10.119 — 2026-09-25

- **Guest login and password.** When creating an LXD instance or a
  machine in the libvirt wizard you can set a user and password or
  generate one — for logging in to the VNC/SPICE screen and the console.
  Empty — as before, key login.
- **The "Login" line** in console and screen windows: the login, when and
  by whom the password was set; "show" reveals it to an administrator
  (audited); "set password" runs a background job: via `lxc exec` and
  `chpasswd` in LXD (a missing user is created with sudo), via
  qemu-guest-agent in libvirt.
- **Storage.** The password is encrypted with a key in the host's data
  directory; it never goes into job parameters, a command line or a log —
  the job takes it from the store into a temporary script. A machine's
  cloud-init gets only a SHA-512 hash. Deleting a guest forgets its
  password.

## v1.10.118 — 2026-09-25

- **Creating an LXD instance or a Podman container is a background job.**
  The standard job log window opens right away: the command, its output,
  image download percentages. Closing the window does not stop the
  creation; the job is visible in "Jobs" (with retry). Before, the window
  just spun, and a long image download could hit the command timeout.
- **A shared "run commands" job** — the base that package and engine
  installs move to next.
- **The job log through the hub** is now a live stream, not polling.

## v1.10.117 — 2026-09-25

- **Windows can be resized.** Every window has a corner at the bottom
  right: drag it to change width and height, double-click for the normal
  size. The button in the title maximizes the window. Logs, the job log,
  editors, the terminal and the machine screen stretch with the window,
  and the size of these kinds of windows is remembered in the browser.
- **The service log window** is wider and taller by default.

## v1.10.116 — 2026-09-25

- **Container and machine load.** For the network, CPU and memory charts
  you pick the source next to the metric: Docker, Podman, LXD or Libvirt.
  LXD is measured from instance state, libvirt machines from `virsh
  domstats`: CPU time, the qemu process memory on the host, network. A
  chart of sent traffic was added.
- **Machine and port availability.** Found and checked automatically:
  published Podman ports, forwarded LXD ports, running LXD instances and
  libvirt machines — ping at their address (a machine's address comes
  from the libvirt DHCP lease or ARP).
- **Your own availability targets** — the "+ target" button: ping, TCP,
  HTTP or HTTPS to any address; deleted from the list, scans never touch
  them.
- **Vulnerabilities inside guests.** The scan checks Debian/Ubuntu
  packages inside LXD instances (via lxd-agent for LXD VMs) and libvirt
  machines (via qemu-guest-agent) — locally and on the hub. A finding's
  origin is "LXD name" or "VM name"; without an agent the scan says so in
  its warnings.

## v1.10.115 — 2026-09-25

- **Container and machine console on hosts under a hub.** It used to run
  as the hub's SSH user: lxc answered "LXD unix socket … permission
  denied", and virsh did not see system machines. Now the Docker, Podman,
  LXD and libvirt console runs as root, like logs and the other actions;
  only administrators can open it, and every connection is audited. The
  host's own terminal still runs as the SSH user.
- **The libvirt console** connects to `qemu:///system` explicitly.

## v1.10.114 — 2026-09-25

- **Screen over SPICE.** For a libvirt machine with SPICE graphics only,
  the "Screen" window uses the spice-html5 client, with Ctrl+Alt+Del. A
  machine with both VNC and SPICE can switch between them.
- **"Add VNC"** for machines without VNC: the machine XML editor opens
  with VNC graphics on 127.0.0.1 already added, and writing goes through
  a diff. The new graphics work after a full shutdown and start.
- **LXD virtual machine screen** — a "screen" icon on a running LXD VM,
  also over SPICE.
- **Third-party licenses** are in `THIRD_PARTY_NOTICES.md` and
  `THIRD_PARTY_NOTICES.en.md`. spice-html5 (LGPL-3.0) ships as separate
  unmodified files with the license texts and loads only when a SPICE
  window opens.

## v1.10.113 — 2026-09-25

- **LXD port forwarding.** "+" in the ports column opens a form (tcp/udp,
  host address and port, instance port), the bin next to a port removes
  it. Writing goes through the configuration window: you see the added
  or removed `proxy` device, a diff before writing, a version in history.
  If the device comes from a profile, the window says so.
- **LXD networks** — a card below the instances: bridges with addresses,
  NAT and who uses them; creating a bridge (`auto`, `none` or your own
  CIDR), deleting a managed network.
- **Images on the host** — a list with size and fingerprint, delete and
  download in advance (`lxc image copy … local: --auto-update`) with live
  output: a new instance from such an image starts without waiting for a
  download.
- **LXD storage pools** — driver, source, size, who uses them.

## v1.10.112 — 2026-09-25

- **LXD instance configuration in a window.** The "edit" icon in the row
  opens what `lxc config edit` does: config (limits, autostart,
  cloud-init), devices, profiles. The `limits.cpu` and `limits.memory`
  fields edit the text; a "saved → draft" diff comes before writing. A
  YAML error shows before writing; if the configuration was changed
  meanwhile, the write is rejected.
- **LXD configuration version history** — the same as for files: every
  edit is kept, diff against the current one, rollback to any version.
  Next to it — the effective configuration with profiles (read-only).

## v1.10.111 — 2026-09-25

- **LXD instance backup.** The "backup" icon in an instance row opens the
  same window as for Docker and Libvirt: an archive via `lxc export`
  (root filesystem or VM disk, configuration and snapshots) with
  percentages in the job, download, restore as a copy under a new name
  (`lxc import`) or over the original — only when the instance is stopped.
- **LXD snapshots.** The "snapshots" icon (with their count) opens the
  list: take one, optionally with memory, restore (`lxc restore`) after a
  confirmation, delete.

## v1.10.110 — 2026-09-25

- **The "Virtual machines" tab is renamed to "Libvirt"**: LXD has virtual
  machines too, and the old name was confusing. The section title is
  "Libvirt — KVM virtual machines".
- **LXD gets closer to Docker and Libvirt.** An instance row shows memory
  and limits (`limits.memory`, `limits.cpu`), used disk, forwarded ports
  (`proxy` devices) with "probe port", autostart as one button
  (`boot.autostart`) and **logs** — the journal inside the instance
  (`journalctl`, syslog when absent) or LXD's own log.

## v1.10.109 — 2026-09-25

- **A virtual machine's screen in the browser (VNC).** A "screen" icon in
  the row of a running machine opens its display right in an nkt window
  (noVNC): an installer, BIOS, a desktop, a machine without network —
  everything a serial console cannot show. Ctrl+Alt+Del, a "view only"
  mode, a VNC password prompt when one is set. Works through the hub too:
  the machine's VNC port listens on the host's 127.0.0.1, and nkt forwards
  it over a WebSocket. The machine needs VNC graphics
  (`graphics type=vnc` — nkt creates machines that way) and the web
  terminal must be enabled.

## v1.10.108 — 2026-09-25

- **A console inside containers and machines.** A "console" icon in the
  row of a running object opens a live terminal in a window (the same as
  "Terminal": resize, copy, search, through the hub too):
  - **Docker / Podman** — `exec` into the container: bash if the image has
    it, otherwise sh; a user can be set (`-u`);
  - **LXD** — `lxc exec` into the instance;
  - **virtual machine** — the guest's serial console (`virsh console`),
    exit with Ctrl+]; if it stays silent, the guest needs a getty on ttyS0
    (the window shows how).
  The web terminal must be enabled (NKT_TERMINAL_ENABLED); on a host under
  the hub the console opens as the host user — it needs the docker/lxd/
  libvirt groups.

## v1.10.107 — 2026-09-25

- **snap and flatpak packages work like "Installed packages".** A filter,
  a grid with checkboxes (the package kind as a tag, channel and origin
  in a tooltip), "Remove selected (N)" and "Clear selection". Removing
  and updating snap/flatpak runs in the command window with live output
  instead of silently.

## v1.10.106 — 2026-09-25

- **LXD from snap now works from nkt.** After installing LXD, the image
  list and instances failed with "exec: "lxc": executable file not found
  in $PATH": snap puts `lxc` into `/snap/bin`, which is not in the
  service PATH, and the snap wrapper itself runs through a setuid helper
  that does not work inside the unit sandbox (NoNewPrivileges). Now
  `/snap/bin` is in the service PATH and `lxc` runs outside the sandbox
  by its full path, like `virsh`. Update nkt on the host.

## v1.10.105 — 2026-09-25

- **Backup and restore progress as a bar.** The job window (and the
  "Step" column in "Jobs") shows the percentage of the current operation
  and what is going on: copying a disk (`qemu-img`), packing volumes, the
  project directory and the archive, unpacking on restore (`tar`). Steps
  without a percentage (saving an image, `virsh define`) show a busy
  indicator with a name. Every job with steps (installing and updating
  hosts and others) got the bar too.

## v1.10.104 — 2026-09-25

- **A machine backup failed right away** ("unary operator expected",
  "Option argument is empty"): the script went as a string through
  systemd-run, and systemd substitutes `${…}` in arguments itself — the
  disk list and snapshot options arrived empty. The script now runs from
  a file. The failed attempt did not touch the machine: no snapshot had
  been created.
- **A safety net for a running machine's backup**: if copying fails after
  the snapshot, the changes are still merged back into the disks
  (`blockcommit`), so the machine is not left on temporary overlay files.

## v1.10.103 — 2026-09-25

- **Backup and restore of machines and containers.** A "backup" icon in
  the row of a libvirt machine, a Docker or Podman container opens a
  window: archives on the host, "create backup" (a background job with a
  live log), download (through the hub too), delete, restore — as a copy
  with a new name or over the original.
  - **Machine:** XML and disks (compressed qcow2). A running one is not
    stopped: disks move to an external snapshot while copying, then the
    changes are merged back (`blockcommit`); consistent with
    qemu-guest-agent. A copy gets new UUID and MACs.
  - **Container:** an image of the current state (`commit` + `save`),
    run options and named volumes. A copy gets its own volumes and no
    published ports.
  - **Compose stack** (a container from compose): the project directory,
    the project volumes and, if checked, the images; restore —
    `compose up`.

## v1.10.102 — 2026-09-25

- **LXD and Podman install from their tabs.** When the engine is missing,
  a banner with an "install" button runs in the command window: Podman
  via apt, LXD via snap; snapd is installed first if missing (Debian has
  none by default), and after LXD — `lxd init --auto` (default storage
  and bridge).
- **Images for "New LXD instance" come as a list.** Three sources:
  `images:` (the LXD image server — Debian, Alpine, Rocky, Fedora,
  Arch…), `ubuntu:` (official Ubuntu) and those already on the host; a
  "container / VM" filter, search, size. The host fetches the remote list
  itself and caches it for a day; without internet the local images and
  a hint on adding an image from a file are shown. A VM image launches
  with `--vm`.

## v1.10.101 — 2026-09-25

- **Creation happens in modal windows**: a new virtual machine, a new
  Podman container, a new LXD instance.
- **Clicking a block opens the edit window** (machine XML, compose,
  nginx, haproxy, caddy): the block text in the editor, "Save" through
  the diff, "delete" right there — instead of a card under the tree.
- **"+ new file" in "Configs"** shows only with a category selected:
  without one the window had nothing to start the path from and spun
  forever. A category with no directory for new files now says so
  instead of spinning.

## v1.10.100 — 2026-09-25

- **Every edit happens in a window, with a diff before writing and the
  history.** "Configs": the page shows the file, "Edit" opens a window
  with the editor, a note, "show changes" and a "History" tab (versions,
  diff, rollback); "Save" shows the diff first and only "Write" writes.
  The same for profiles, hub scripts, model instructions (prompts) and
  the file editor in the browser. The machine configuration window and
  the compose window on the Docker page get a "History" tab.
- **Deleting a machine is one button.** The separate "delete with disks"
  icon is gone: the confirmation window has a "delete the machine's disks
  too" checkbox, off by default.

## v1.10.99 — 2026-09-25

- **One button instead of a "start / stop" pair.** Services, Docker,
  Podman, LXD, virtual machines and the nkt service in the host list now
  have a single power button by state: running — "stop", stopped —
  "start", paused — "resume", in transition — busy. Restart, reload,
  pause and force power-off show only when they make sense (on a running
  one).
- **Autostart is one button too**: services get a single button by the
  current state instead of an "enable / disable autostart" pair
  (machines and machine networks already had it).

## v1.10.98 — 2026-09-25

- **Editing a block works again.** The block edit window (machine XML,
  docker compose, nginx, haproxy, caddy) sent the operation "edit", which
  the server did not know — "unknown operation \"edit\"". Fixed.

## v1.10.97 — 2026-09-25

- **Starting a container runs in nkt's command window, with the reason.**
  A failure used to show "HTTP 500" with no explanation (the Docker API
  answers with a code and puts the reason in the body). The reason is
  now in the message ("port is already allocated", "no such image"…),
  and start/restart run in the standard window: the `docker start`
  output, the state a few seconds later and, if the container is not
  running, the tail of its logs where the cause usually is. Same for
  Podman.
- **Container logs** — an icon in the row (Docker and Podman): live
  `docker logs` in a window, tail 200/1000/5000 lines, "follow",
  "timestamps".
- **Docker compose as blocks: not only services.** The `networks`,
  `volumes`, `secrets` and `configs` sections as entries: edit, delete,
  `+ network`/`+ volume`/`+ secret`/`+ config` with a template; a missing
  section is created together with its first entry.
- **A diff before writing a block** for every service (nginx, haproxy,
  caddy, compose, libvirt): "Save" shows "on disk → after the edit",
  "Write" applies — as in the machine XML editor.

## v1.10.96 — 2026-09-25

- **AI help with a configuration.** In "Configs" a bulb sits in the header
  of every open file (any service) and next to the selected program with
  a "what do you need?" field: the answer is "what is configured / what
  to fix / example" with a fragment for the task. The instruction is the
  third editable one in "About". Passwords, keys, tokens and password
  hashes (WireGuard, kubeconfig, htpasswd, shadow…) are cut from the
  text; with "hide addresses and names" on, so are addresses and names.
- **Block mode for a machine's XML.** The virtual machine configuration
  editor gets a "blocks" tab: domain elements (`name`, `memory`, `vcpu`,
  `os`…) and devices one by one (disk, network interface, graphics…) —
  edit, delete, `+ disk`/`+ interface`/`+ graphics` with a template;
  writes go through `virt-xml-validate` and version history. The same
  mode is available for the machine XML in "Configs".

## v1.10.95 — 2026-09-25

- **Disks → Files: `/tmp` is back, and only existing folders are
  listed.** The host unit now has `PrivateTmp=no`, so the browser shows
  the real `/tmp` rather than the service's private one (on a host with
  the old unit `/tmp` stays out of the list until the host is updated).
  Roots missing on disk (`/srv`, `/var/www`…) are no longer shown.

## v1.10.94 — 2026-09-25

- Port probe: when the response is a single-page JavaScript application
  (SvelteKit, React, Vue…), the empty "render" frame now says why it is
  empty: scripts and assets from the address are deliberately off in the
  sandbox, the port answers and the HTML arrived — see "text".

## v1.10.93 — 2026-09-25

- **Large uploads no longer fail with "i/o timeout".** A cluster image on
  the hub and a custom machine image to a host (through the hub) sat
  under the common 30-second body read and the 2-minute ceiling; image
  uploads now have their own limit — 6 hours.
- **"Add your own image" on a host through the hub** answered "Unknown
  API method: /api/vm/images/upload": the request went to the hub
  itself without the host prefix. Fixed.

## v1.10.92 — 2026-09-24

- Resource map: a condition made redundant by the early "no data" return
  above it is removed (CodeQL #158).

## v1.10.91 — 2026-09-24

- **Hosts no longer look "behind" after a hub self-update.** An open tab
  compared host versions with the hub version remembered at page load;
  after the hub updated, every host looked behind, "update all (N)"
  counted them and each "open" reinstalled the very same version (a
  "done, 6 s" job again and again). The hub version now comes with the
  host list response, and the header re-reads the hub info once it
  notices a version change.

## v1.10.90 — 2026-09-24

- **The hub key comes with ready-made commands.** The public-key window
  (when adding a host, via the "key" button in the row) shows, next to
  the key, a command to run on the host itself (creates `~/.ssh`, appends
  the key to `authorized_keys`, sets permissions) and a command from your
  machine over `ssh` with the host's address, port and user; each has a
  "copy" button.
- **"The nkt API is not up" — with a diagnosis.** When SSH answers but the
  host API does not, the hub collects over SSH the unit state, who
  listens on the port and the last journal lines of the service, and adds
  them to the error and to the "unreachable" label: it shows whether nkt
  restarts in a loop, the port is taken or the listener is just not up
  yet.

## v1.10.89 — 2026-09-24

- **An nkt restart on a host no longer fails requests.** After "upgrade
  packages" (or a self-update) the service is not listening for a few
  seconds, and pages failed with "connection refused". Now, if the host
  answered over SSH recently, the hub waits up to 20 s and retries the
  login; if the API never comes back it says so plainly: "SSH answers,
  but the nkt API is not up — 'update' from the hub reinstalls and
  restarts the service". The same hint sits on the "unreachable" label
  in the host list.
- **"Update all" no longer loses hosts.** No more than three are updated
  at once (the rest wait — visible in the job log): dozens of SSH
  connections at the same time hit sshd or jump-host limits and hosts
  ended up "unreachable" although "open" updated them fine. A transient
  SSH error (refused, reset, timeout) is retried three times with a
  pause. After a successful update the host is polled immediately — the
  "unreachable" label does not linger until the next tick.

## v1.10.88 — 2026-09-24

- Resource map: a redundant condition when handing the graph to the
  architecture review is removed (CodeQL #157).

## v1.10.87 — 2026-09-24

- Row action icons in the standard blue (like links), dangerous ones red:
  Services, Containers & VMs, Hosts and the other tables; "probe port"
  and the AI bulb without an answer (it used to be grey) too. A bulb with
  an answer is orange, with an answer from another host — filled blue.

## v1.10.86 — 2026-09-24

- **The AI bulb on any configuration edit error.** It used to appear only
  after a validation rollback; now also when the write never happened (a
  request error: path, version conflict, validator) — in the config
  editor, the new-file form, the block editor and the machine XML editor.

## v1.10.85 — 2026-09-24

- **The machine configuration editor is a modal.** The pencil in a
  machine's row opens the XML editor as a window instead of a card at the
  very bottom of the page; the pre-write diff opens on top of it.
- **The architecture review looks at what is on the map.** Nodes hidden
  by "hide stopped services" and "problems only" are left out of the
  request; the review card says how many nodes out of how many are
  reviewed.
- **AI on a failed configuration edit.** When a write fails validation or
  apply and is rolled back, the failure banner gets a bulb: the model
  receives the check output and the diff of the edit, with the task to
  explain and show a corrected fragment.
- **Secrets never reach the model**: passwords, tokens, API keys, private
  keys, `Authorization` headers and credentials in URLs are cut from the
  request regardless of the "hide addresses and names" checkbox.

## v1.10.84 — 2026-09-24

- **The AI answer stays with the finding.** A bulb with a saved answer is
  orange and opens it without a new request; under the answer — the date,
  "ask again" and "delete answer". If the same finding was already
  analysed on another host, the bulb is blue: that answer is shown first
  with a note where it came from, and a request for this host is a
  separate button.
- **Model instructions (prompts)** are editable in "About": for finding
  analysis and for the architecture review, in Russian and English.
  Saving goes through a window with a diff against the default; "restore
  default" removes the edit.
- **Diff before writing a machine configuration**: the libvirt XML editor
  shows the "on disk → draft" changes in a modal, and `virsh define` runs
  only after confirmation. The config editor gets a "show changes" button.
- **Export/import** carries the AI settings (the API key is re-encrypted
  with the new hub's master key), edited instructions and the beta update
  channel.

## v1.10.83 — 2026-09-24

- **Beta releases.** The tag `vX.Y.Z-beta` builds a beta: the release is
  marked pre-release, the binary carries version `X.Y.Z-beta`, the hub
  image is published as `:X.Y.Z-beta` and `:beta` (`:latest` is left
  alone). "About" gets a **"use beta versions"** checkbox: with it betas
  count as updates; without it a hub on a beta updates to the stable
  build of the same version once it is out. A beta build shows a "beta"
  badge in the header.
- **AI analysis no longer hangs until an error.** The cause was the UI's
  general 30 s request timeout and the hub's 90 s limit: a local model
  with a long analysis could not make it, while "Test" with its short
  question could. AI now has its own **"answer wait time"** setting
  (10–1800 s), the analysis window shows a seconds counter, and a clear
  refusal with a hint arrives when the time is up.

## v1.10.82 — 2026-09-24

- **"What's new" no longer disappears after updating.** While no next
  version is out, "About" keeps showing the installed version's notes —
  what just arrived is more useful than an empty space. Once a newer
  version appears, the block switches to its notes by itself.
- **A "Test" button in the AI settings.** A short probe request using
  whatever is in the form right now (no need to retype the key — an
  empty field means "use the stored one"): it shows the model's reply
  and how long it took. A wrong address or key shows up immediately
  instead of at the first analysis; the daily limit does not block the
  test.
- **The AI bulb where it was missing**: the "Miners and signs of
  compromise" hits (the button used to be only on ClamAV findings) and
  the "What's broken" card on the overview.

## v1.10.81 — 2026-09-24

- Security checks: the cookie-attribute rule (G124) moved into the
  config with an explanation — it looks at any `http.Cookie`, while on
  the hub these are outgoing requests to a host's API where
  `Secure`/`HttpOnly` mean nothing; the browser session cookie is
  unchanged — `HttpOnly`, `SameSite=Lax`, `Secure` per
  `NKT_COOKIE_SECURE`.
- Resource map: dropped a redundant condition when passing the host id
  to the architecture review.

## v1.10.80 — 2026-09-24

- **AI analysis of findings and architecture.** One setting for the
  whole installation — a card in "About" on the hub: provider
  **Anthropic** or **OpenAI-compatible** (local ones included — Ollama,
  vLLM, LM Studio), address, model, key. The key is stored encrypted on
  the hub and never handed out, requests go from the hub — **hosts need
  no internet**. Everything is off by default.
- A bulb button **"explain"** in the row of a finding, a vulnerability,
  a malware hit, a hub alert and next to a job error: what it means, why
  it matters here (what is nearby on the host — ports, containers,
  firewall — is added to the request) and what to do, step by step with
  commands. **The model runs nothing** — commands are shown, you apply
  them.
- **Architecture review** on the "Resource map": single points of
  failure, needless exposure, inconsistencies, where to start — over the
  whole map; on the hub the same across all hosts. Reviews are kept with
  their date.
- What leaves the machine: by default host names, IPs, domains and
  e-mail are replaced with aliases and restored in the answer; "show
  request" shows what was sent verbatim. Answers are cached (one finding
  across ten hosts is one request) and spending is capped by a daily
  limit.

## v1.10.79 — 2026-09-24

- **The host API port is configurable** — globally on the hub
  (`NKT_HUB_HOST_API_PORT`, 8077 by default) and per host (the "API
  port" field in its form, empty means the hub's). Needed when 8077 is
  taken on the host; the port is still localhost-only and never exposed.
  Changing it on an existing host restarts the install to rewrite
  `nkt.env`. The port is part of export/import.
- The host address in the list is **selectable with the mouse** again —
  dragging a row into another group swallowed the selection, so the
  address could not be copied.
- Every libvirt machine now has a **"machine configuration (XML)"**
  icon: it opens `/etc/libvirt/qemu/<name>.xml` in the config editor
  with version history and `virsh define` on save.

## v1.10.78 — 2026-09-22

- The write-path check (absolute, cleaned, no `..`) now sits in both
  write points instead of a shared helper — visible right where it
  matters, to a reader of the code and to the CI code scanner alike.

## v1.10.77 — 2026-09-22

- Go toolchain extraction on the hub now goes through `os.Root`:
  **nothing** escapes the extraction directory any more — not `..` in a
  name, not an absolute path, not a write through a symlink the archive
  itself created (the last one slipped past the previous name check,
  which was purely lexical). A test for that escape was added.
- Extraction of the trivy archive is size-capped (512 MB per file) — in
  case the source ever turns out not to be the one expected.
- `collect.WriteFile` validates the path itself: absolute, cleaned, free
  of `..`. Who may write into a given directory is still decided by the
  callers.

## v1.10.76 — 2026-09-22

- The release workflow failed while uploading assets ("read
  dist/deploy: is a directory"): the manifests with the exact image
  version now sit next to the binaries instead of a subdirectory, and
  their checksums land in `SHA256SUMS` —
  `docker-compose.hub.release.yml` and `k8s-hub.yaml`.

## v1.10.75 — 2026-09-22

- CI security checks now recognize the fixes from earlier versions
  (CodeQL could not connect the check with the action): the symlink
  target from an archive is now **returned** by the checking function
  (`safeSymlinkTarget`), the log line cap sits right at the allocation,
  and the hub cache file path is built in a single place (`cacheFile`)
  that refuses anything escaping the cache directory — used by every
  access to it (packages, files by URL, the registry mirror).
- A `Close` error when writing a file is no longer lost even on the
  error path: it is returned alongside (`errors.Join`).

## v1.10.74 — 2026-09-22

- **File upload: lost files.** A failed file is retried up to three
  times (0.5 → 2 → 5 s) — a single drop no longer loses it silently; the
  rest go with the **"retry failed"** button. Before sending a file the
  hub checks that the connection to the host is alive and replaces a
  dead one: a request with a body has no second attempt, and that is
  exactly where "host unreachable" came from. Two upload streams instead
  of three.
- **A "skip hidden" checkbox** next to "upload folder", **on by
  default**: hidden files and folders (`.git`, `.env`, `.venv/…`) and
  whatever the uploaded folder's `.gitignore` lists are not uploaded
  (nested ones included, with `!` negations, `**` and directory
  anchoring). The summary shows how many were skipped; uncheck it to
  upload everything as is.

## v1.10.73 — 2026-09-22

- Frontend dependencies: `vite` 5 → 8, `@vitejs/plugin-react` 6,
  `react-router-dom` 6 → 7 — closes the dev-server advisories (`vite`,
  `esbuild`, `launch-editor`) and two in `react-router` (open redirect
  and constructor execution during hydration; neither applied to nkt —
  navigation targets are hardcoded and SSR is not used).
- Releases now carry `docker-compose.hub.release.yml` and `hub.yaml`
  with the **exact image version** instead of `:latest` — a mutable tag
  can be repointed, and the hub volume holds the master key. In the
  repository the manifests stay on `:latest` so `docker compose pull`
  keeps working.

## v1.10.72 — 2026-09-22

- The host overview now shows **uptime** ("Up 27d 4h") under the
  summary. The color compares it with your previous visit to that page:
  **green** if the machine has not rebooted (uptime grew by exactly the
  elapsed time), **red** if it has (uptime dropped), no color on the
  first visit or a clock jump. The previous value is remembered in the
  browser per host name.
- The hub records an **alert** for it — "host rebooted: up 5 min,
  previously up 27 d" — a new `rebooted` kind with its own
  record/notify setting. No false positives: uptime only drops after a
  boot.
- `/api/overview` serves `uptime_s`; hosts with an older nkt do not know
  the field — then no uptime is shown and no alerts are recorded.

## v1.10.71 — 2026-09-22

- **"Files" on a host: empty folders and "uploads do not appear".** The
  host unit was built with `ProtectHome=yes` — the nkt service could not
  see `/home` at all: the browser showed empty folders, and a file
  written there from outside the sandbox never appeared in the listing.
  It is now `ProtectHome=read-only` (update nkt on the host and the unit
  is rewritten); until then the "Files" section warns about it and an
  upload into an invisible directory answers with a clear error instead
  of "ok".
- `/tmp` is no longer a default browser root: the unit has its own
  `/tmp` (`PrivateTmp=yes`), which is not the directory files are put
  into from outside. Add it to `NKT_FILES_ROOTS` if you need it.
- The listing refreshes **while** an upload runs (every 1.5 s), not only
  at the end, and right after `git clone`; next to "new folder" there is
  a **"refresh"** button.

## v1.10.70 — 2026-09-22

- **The SSH host key is recorded** on the first connection and required
  on every later one (like `known_hosts`): a swapped key fails with "SSH
  host key changed: known …, presented …" instead of logging in with the
  password to a possibly foreign machine. The host form shows the
  fingerprint and has "forget host key" (after a reinstall). The key is
  part of export/import. Existing hosts record their key on the first
  connection after the update.
- **The hub container runs as non-root** (uid 1000): `Dockerfile.hub`
  with `USER nkt`, the Go build cache in the data volume, a
  `HEALTHCHECK`; the Kubernetes manifest — `runAsNonRoot`, `fsGroup`,
  `readOnlyRootFilesystem`, `drop: [ALL]`, `seccomp`, resource limits. A
  data volume created by an earlier root-run version must be handed to
  uid 1000 once — the hub exits at start with the `chown` command
  (HUB.md, section 2.2). The plain nkt image stays root: it needs the
  host's /etc, systemd and Docker socket.

## v1.10.69 — 2026-09-22

- From the CodeQL/gosec/Trivy findings in the Security tab:
  - **Firewall**: the confirmation for a critical port (22 and others)
    did not work — the dialog appeared, but the rule was applied without
    waiting for the answer (a missing `await`); declining now really
    stops adding or deleting the rule.
  - **Registry mirror** in the hub cache: `?ns=` accepts only a host
    name — before, `..` in it could write a file outside the cache
    directory and request an arbitrary address.
  - Go toolchain extraction on the hub: symlink targets from the archive
    are checked against escaping the directory.
  - Logs: `?lines=` capped at 20000 (it sized a buffer), the unit name
    for `journalctl -u` is validated by characters.
  - A `Close` error when writing a file is no longer lost (trivy, config
    files).
  - `react-router-dom` 6.30.6 (CVE-2026-53668).

## v1.10.68 — 2026-09-22

- CI: the `trivy` job failed at setup — the `trivy-action@0.28.0` tag
  does not exist; now `v0.36.0`. CodeQL bumped to v4 (v3 is deprecated).

## v1.10.67 — 2026-09-22

- Security checks in CI instead of a third-party bot: govulncheck and
  gitleaks (blocking), CodeQL for Go and TypeScript, gosec and Trivy
  (into the Security tab), Dependabot for dependencies —
  `.github/workflows/security.yml`, `.github/dependabot.yml`,
  `.gitleaks.toml`, `.gosec.json`.
- Go 1.26.8 and `golang.org/x/crypto` 0.56: closes 33 known
  vulnerabilities of the standard library and the ssh package that
  govulncheck found in called code on 1.25.0 (release binaries were
  built with them).
- Fallback channel: TLS session resumption is explicitly off — the
  certificate pin is checked on every connection.

## v1.10.66 — 2026-09-22

- Security: key files (`ssh_host_*_key`, `id_*`, `*.key`, `*.pem`) can no
  longer be read through the config editor by typing a path under an
  allowed root (e.g. `/etc/ssh`) — before, they were only hidden from the
  listing. Refused for read, blocks, version history and version content
  (Aikido finding, PR #5).

## v1.10.65 — 2026-09-19

- **Installing and updating nkt on a host is a hub job.** The log is in
  the same window as every other job (live stream, in the reader's
  language), listed in "Jobs", survives a page reload and a hub restart;
  cancel — with the button in the host row. "Update all" starts a job
  per outdated host and returns right away — progress is in "Jobs" and
  in the row statuses. Starting again on a host whose install is already
  running opens its log instead of starting a second one. Installing a
  node while creating a machine or a cluster is a nested job whose log
  is copied into the parent.

## v1.10.64 — 2026-09-19

- Binary delivery to a host: the "GitHub from host vs SFTP from hub"
  probe now runs on **every** install and update — the previous result
  is not remembered, whichever is faster and available right now wins.
- The privacy mode checkbox moved to "About" (a "Privacy mode" card); on
  a standalone nkt without a hub it stays at the bottom of the menu,
  after the theme.

## v1.10.63 — 2026-09-19

- Privacy mode: a single checkbox right after the theme selector, no
  caption (the description is in the tooltip); the "nkt" brand in the
  header is a blue badge, orange in privacy mode.
- Documentation site: a new "Kubernetes clusters" page (network modes
  between hosts and what each needs, dry run, images, presets, hub cache,
  kubectl, "try again"), updated "Hub", "Alerts, jobs, updates" (retry,
  log language, privacy mode, file and registry cache) and the feature
  list — in both languages.
- TODO: the plan for connecting nodes across hosts that cannot see each
  other (WireGuard through the hub), Cilium parameters for ClusterMesh and
  "connect clusters".

## v1.10.62 — 2026-09-19

- Privacy mode now covers **modal windows** too — titles with a
  host/machine/domain name, the name, address, user and key fields of
  the host and machine forms, "find machines" credentials, install and
  renewal logs, service logs, certificate configuration snippets,
  confirmation texts, the host picker in the cluster form. **Domains**
  are blurred in free text and paths (including
  `/etc/letsencrypt/live/<domain>/…` and `<domain>.pem`), certificate
  domains always; the host name in the bar above the page and the
  "What's broken" card on the overview as well. The mode mark is the
  colored "nkt" brand in the header instead of a corner badge.

## v1.10.61 — 2026-09-19

- **Job logs, notifications and release notes in the reader's
  language.** Lines of job logs, job titles, current step and error, and
  the details of hub notifications are now stored as message keys with
  arguments, and are rendered in the language of whoever reads them —
  a job run under a Russian UI reads in English for an English reader and
  vice versa. Older lines stay as they were written; raw tool output
  (apt, kubeadm, ssh) is shown as is.
- "About" shows the release notes of the newer version in the UI
  language: releases now carry both `WHATSNEW.md` and `WHATSNEW.en.md`
  (this file), separated by `<!-- en -->` in the release body.
- Cluster preflight plan lines, HTTP codes in image errors and the
  script template comment are localized too.

## v1.10.60 — 2026-09-19

- **Privacy mode** — a "hide sensitive" checkbox in the sidebar: for
  screen sharing, addresses and names of hosts and machines, users, keys
  and tokens, cluster API addresses, certificate domains and IP/MAC
  addresses are blurred on every page; in logs, notifications,
  "Findings" and audit — IPv4/IPv6, MAC, e-mail and the host names from
  the hub's list; terminal, logs and topology — as a whole. Remembered in
  the browser, a "privacy mode" badge in the corner.

## v1.10.59 — 2026-09-19

- "New cluster on several hosts": **saved presets** — "save preset"
  remembers the whole form under a name on the hub, picking a preset from
  the list fills the form (hosts are matched by name, the form reports
  missing ones), "delete preset". Presets are part of hub export/import.

## v1.10.58 — 2026-09-19

- Cluster dry run: an inactive libvirt network is no longer a warning but
  "will be started on creation"; with "prepare as well" the network is
  brought up (or created as NAT) right away.
- If the host has the hub cache open, the hub checks links itself and
  puts the files into its cache ("in hub cache: … (N MB)") instead of
  the host checking through the tunnel — spurious "unavailable: deadline
  exceeded" on GitHub redirects are gone. With preparation the hub
  downloads the big things in advance too: the k3s binary with checksums
  and airgap images, Cilium CLI, the machine image. Checks from a host
  without the cache use a 30 s timeout.

## v1.10.57 — 2026-09-19

- Hub export/import — format 3: **Kubernetes clusters** are carried over
  (record, nodes with roles, API address, encrypted kubeconfig and
  WireGuard plan — re-encrypted with the built-in key like host
  secrets), new host fields (machine connection, binary delivery), script
  revision history, package cache limit and the list of cluster images
  (files are copied by hand — import lists the missing ones). Files of
  formats 1 and 2 still load; a cluster whose name is taken is skipped,
  not duplicated.

## v1.10.56 — 2026-09-19

- "Find machines on host": SSH credentials (user, port, password) are
  per checked machine, under its row, prefilled from the shared defaults
  above; "check access" uses that machine's port and each machine is
  added with its own credentials.

## v1.10.55 — 2026-09-19

- "Add host": the "Prepare new host" block is visible on both tabs; on
  "Manual" (hub key) it is off by default, on "Auto setup" it is on.
  Before, the block was hidden on "Manual" while the preparation still
  ran.
- Install log: the probe summary line ("GitHub from host … SFTP from
  hub …") is no longer overwritten by the upload progress line — progress
  replaces only its own previous mark.

## v1.10.54 — 2026-09-19

- The hub connects to a machine **directly** when its SSH port answers
  the hub without the host ("auto" mode; the probe result is remembered
  for 10 minutes), otherwise through the host as before. The machine form
  has a "Connection to machine" field: auto / direct / via host. This
  fixes machines on **macvtap**: the host does not see its own macvtap
  guests ("No route to host"), while the hub on the same network does.
- "Find machines on host": every machine lists all its addresses (only
  from the machine's own NICs, without loopback/link-local and the
  guest's internal bridges), with a choice when there are several; the
  **"check access"** button probes the chosen address from the host and
  from the hub and writes a one-line diagnosis (including macvtap); the
  chosen address and connection mode go into the record on add.

## v1.10.53 — 2026-09-19

- A cluster no longer creates a host group with its name — nodes are
  visible under their host and in the cluster card anyway; such old
  groups are removed when the hub starts.
- Removing a machine from the host list: all checkboxes ("delete
  machine", "disks" and the rest) are off by default — "remove" deletes
  only the hub record, the machine is touched only by an explicit
  checkbox.
- "Add host": the "Manual" tab is first and default.
- Fixed: machines found on a host (and machines on a bridge) could get
  `127.0.0.1` as their address — the guest agent lists `lo` first;
  loopback and link-local are no longer counted as machine addresses.

## v1.10.52 — 2026-09-18

- "kubectl" terminal: `KUBECONFIG` is passed to the shell explicitly via
  the environment (not only through the rc file — `sudo` resets the
  environment and a foreign bashrc could override it), the admin config
  is checked to exist on the node before launch (a clear refusal on a
  worker), and the greeting shows whether the config is readable.
  Before, kubectl could silently go to localhost:8080.

## v1.10.51 — 2026-09-18

- A **"kubectl"** button on a ready cluster (and on the Kubernetes tab of
  a control plane): opens, in a separate window, a terminal on the first
  control plane with `kubectl` ready — `KUBECONFIG` pointing at the
  admin config, completion, the `k` alias. It is the ordinary host
  terminal in `?kubectl=1` mode; no external API access needed.

## v1.10.50 — 2026-09-18

- Both cluster creation dialogs have a **"Kubernetes version"** field:
  the current stable (default) and the three previous branches; for
  kubeadm this is the `pkgs.k8s.io` branch, for k3s the channel
  (`v1.36`), one for all nodes. The hint explains that the API port
  inside the node is always 6443 and the port in "publish outside"
  belongs to the host.

## v1.10.49 — 2026-09-18

- Clusters: before installing a role the node is updated to the hub's
  nkt version — the installation steps are run by nkt on the node
  itself, and a machine created by an older hub (or a lagging bare-metal
  host) would otherwise run old scripts (visible in the log as "keeping
  the existing config.toml" and "already exists" on retry).

## v1.10.48 — 2026-09-18

- **"Try again"** in the log window of a failed job (hub and host) and
  **"resume"** on a cluster in the "error" state: a new job is started
  with the same parameters and the saved state — created machines, the
  tunnel and installed roles are skipped, the failed step is redone; the
  old log stays. Resumable: cluster creation, scripts (answers to
  questions are kept for an hour after a failure), Kubernetes install on
  a host (done steps are skipped), machine creation, profile
  application. If the cluster record is already gone (preflight failure)
  the job says so.

## v1.10.47 — 2026-09-18

- Fixed: kubeadm init failed at the last phase (`addon/coredns`, API
  timeout) — the containerd config from the Debian package was kept as
  is, without `SystemdCgroup = true`, and kubelet (systemd driver)
  disagreed with containerd (cgroupfs). Now a custom `config.toml` is
  kept only if it already has runc settings with `SystemdCgroup`; the
  distribution stub and Docker's config are replaced by the default
  config (copy in `config.toml.nkt-bak`), `SystemdCgroup` is always
  enabled, and the `pause` image is the one kubeadm of this version
  expects.
- `kubeadm init` takes the version from kubeadm itself instead of
  fetching `stable-1.txt` from the internet (the node may not have it);
  on retry the leftovers of a failed init/join are removed with `kubeadm
  reset`, a live node is not touched.

## v1.10.46 — 2026-09-18

- "Clusters" section: a **"Cluster images"** card — your own
  qcow2/img/raw is uploaded to the hub once (up to 10 GB) and chosen in
  the placement as "from hub: …" (`hub:<file>`; in scripts — `image
  hub:<file>`). On creation the hub uploads the image to every cluster
  host that lacks it, with progress in the log; the dry run shows whether
  the image is in the library and on the hosts. The same list is
  available in the host's "new cluster" dialog.

## v1.10.45 — 2026-09-18

- Fixed: kubeadm on Debian 13 failed with "The repository
  'https://pkgs.k8s.io/core:/stable:/v1.31/deb InRelease' is not
  signed" — apt there verifies signatures with `sqv`, and the old v1.31
  branch is signed in a way `sqv` rejects ("Signature Packet v3 is not
  considered secure"). The Kubernetes version is no longer hardcoded: on
  creation the hub learns the current stable from
  `dl.k8s.io/release/stable.txt` (1.37 now; 1.34 without access), stores
  it in the cluster and installs the same one on all nodes, including
  workers added later. In scripts — `version 1.34`, in the API —
  `k8s_version`.

## v1.10.44 — 2026-09-18

- Host without internet access: everything clusters and machines need
  now goes through the hub cache (the same `127.0.0.1:3142` port as apt)
  and **stays on the hub**:
  - **files by URL** (`/nkt/artifact?url=…`) — the k3s installer and
    binary with airgap images (a k3s node needs no internet at all),
    Cilium CLI, the `pkgs.k8s.io` key, the Flannel manifest, cloud
    machine images; versioned URLs are kept forever, the rest is
    refreshed every 6 hours, and with the source down the copy is
    served;
  - **registry mirror** (`/v2/…`, pull-through cache) for docker.io,
    quay.io, registry.k8s.io, ghcr.io, gcr.io — containerd on k3s and
    kubeadm nodes is configured for it automatically; layers and
    manifests are kept forever, a node without internet pulls the images
    the hub has already seen.
  A host with internet uses the cache too: a file or image is downloaded
  from GitHub/registry once to the hub, not once per node. With the port
  closed ("apt via hub" unchecked or the hub not connected) everything
  goes direct as before; a foreign proxy on 3142 is not mistaken for
  ours.
- The cluster dry run checks links from the host through the hub cache
  when it is there and says downloads will go through the hub.

## v1.10.43 — 2026-09-18

- Kubernetes install on a host: when a step fails, the log and the error
  text carry the real cause from stderr (`E: …` of apt/dpkg) instead of
  the last stdout line like "Processing triggers for libc-bin".
- Every `apt-get` call in the steps waits up to 10 minutes for the dpkg
  lock (`DPkg::Lock::Timeout`): on a fresh machine it is held by
  `apt-daily`/`unattended-upgrades` and the install failed with exit
  100.

## v1.10.42 — 2026-09-18

- Fixed: a kubeadm node failed at the preparation step with `containerd:
  not found` — containerd was configured before it was installed. It is
  now a separate step after the packages, taking into account what the
  machine already has: on a VM from a cloud image the distribution
  package is installed; on a bare-metal host an existing containerd
  (including Docker's `containerd.io`) is not reinstalled — CRI is
  enabled (Docker disables it in config.toml) along with
  `SystemdCgroup`, the previous config is saved as
  `config.toml.nkt-bak`, Docker containers are not stopped by the
  restart. `/etc/default/kubelet` is written after the package install.

## v1.10.41 — 2026-09-18

- Fixed: real cluster creation always failed the "cluster already
  exists" check — it found the record of the cluster being created. The
  own record no longer counts as a taken name.
- If the checks fail before the first machine, the cluster record and the
  empty host group are removed automatically — no empty "cluster" is
  left in the list and a rerun does not trip over the name. The job
  error lists the failed items ("checks failed: 2 — no /dev/kvm; port 80
  in use") instead of just "fix first".
- Job log: checklist lines are colored — ✓ green, ✗ red, ! yellow.

## v1.10.40 — 2026-09-18

- Installing and updating nkt on a host: the binary is now delivered the
  fastest way. On the first delivery the hub measures both — GitHub
  Releases from the host itself (`curl`) and SFTP from the hub — and
  logs "GitHub from host X MB/s, SFTP from hub Y MB/s — …"; the choice
  is remembered per host and the probe is not repeated. From GitHub the
  host takes exactly the file in the hub cache (the `SHA256SUMS` sum is
  verified on the host); if the download fails, the binary is uploaded
  over SFTP in the same job and the choice is reset. Progress "Host
  downloads the binary from GitHub… N%" is shown in the window.

## v1.10.39 — 2026-09-18

- Installing and updating nkt on a host: the binary is uploaded over
  SFTP with concurrent packets instead of one at a time waiting for each
  reply — on a distant host that was a minute of "Uploading binary… N%"
  on an idle link. The line is now "Uploading binary to host over
  SSH…" so it is not confused with the download.
- Downloading a release binary from GitHub Releases on the hub shows
  "N% (X of Y MB)" progress instead of staying silent.

## v1.10.38 — 2026-09-18

- Cluster dry run (in "Clusters" and in the host dialog): the log opens
  over the form, not instead of it — after the checks the settings are
  still there, ready to adjust and create.

## v1.10.37 — 2026-09-18

- The "New cluster on several hosts" dialog reworked: the placement row
  fits in two lines without horizontal scrolling; the image is a list
  from the host catalogue (marked "will be downloaded"), the bridge is a
  list of the host's bridges (or a note that there are none); the "What"
  column became "Node" (virtual machines / the host itself) with
  explanations; hints for the flavor and every network mode; the form
  itself reports a wrong number of control planes, three control planes
  with kubeadm and a missing bridge.
- WireGuard: "host address for peers" per host (when the hub reaches the
  host by an address the peers cannot see); the dry run rejects
  `127.0.0.1`/`localhost` and the same address on two hosts; after the
  tunnel is up, if a peer does not answer, the handshake tells "UDP 51820
  closed or wrong address" from a plain refusal. In scripts — `endpoint
  ADDRESS` in the placement host line.
- Removed the double dash for not-yet-downloaded images in the cluster
  dialogs.

## v1.10.36 — 2026-09-18

- Scripts: `k8s create` can place across several hosts like the table in
  "Clusters" — `nodes "hv1: cp 1, w 2; hv2: w 2; hv3: host w"` (`cp`/`w
  N` — machines with a role, `host cp|w` — the host itself as a node,
  `bridge BRIDGE` per host or shared), `network nat|bridge|wireguard` —
  the network between hosts. Help and example updated; a script dry run
  now fails when the cluster checks do not pass.

## v1.10.35 — 2026-09-18

- "Clusters": **WireGuard** as the network between hosts — hosts need
  not share a segment. The hub generates keys (stored encrypted),
  installs `wireguard-tools` on the hosts, brings up `wg-quick@nktwg<N>`
  and creates a separate libvirt network for the cluster machines on
  every host; peer subnets are routed through the tunnel, nodes see each
  other by their real addresses (no libvirt masquerade), a host node
  gets `--node-ip` inside the tunnel. Before creating machines the hub
  checks the hosts answer each other through the tunnel; deleting the
  cluster removes the tunnel and the network.
- Dry run in WireGuard mode: the host address as endpoint,
  `wireguard-tools` present (with preparation — downloaded into the
  cache), ping between hosts.
- Host API: `GET/POST/DELETE /api/vm/wgmesh[/{name}]`, `GET
  /api/net/ping?ip=`; `/api/vm/preflight` has a `wireguard` field.

## v1.10.34 — 2026-09-18

- The script test with an unreachable host no longer depends on how fast
  SSH refuses (time margin).

## v1.10.33 — 2026-09-18

- "Clusters" section on the hub: all clusters and creating a cluster on
  several hosts — a placement table (host → role → N machines or the
  host itself → sizes, image, network/bridge), network between hosts
  (NAT for one host, bridge for several; WireGuard in the next version),
  Cilium, publishing from the first control plane's host, "Dry run" with
  a per-host checklist (host node — Kubernetes not yet installed, bridge
  present) and preparation. A host node stays in the list when the
  cluster is deleted.
