---
title: "Mission and Related Projects"
linkTitle: "Mission and Related Projects"
weight: 50
---

Our goal is to help make cloud computing more sustainable. This is why Joulie was started, and why we keep developing it.

No single tool gets there alone. The projects below share this goal and approach it from a different angle: have a look, one of them may fit your needs better than Joulie, or work well next to it.

## Related projects

- [Kepler](https://github.com/sustainable-computing-io/kepler) measures the energy used by containers, pods and nodes, while Joulie acts on such measurements, [Kepler's included]({{< relref "/docs/architecture/telemetry.md#the-queries" >}}).
- [GEOPM](https://github.com/geopm/geopm) lets users and administrators read and tune the power settings of a Linux host for the application it runs, while Joulie sets power caps from one policy for the whole Kubernetes cluster.
- [kube-green](https://github.com/kube-green/kube-green) shuts down workloads when nobody needs them, such as development environments at night, while Joulie manages the power of the nodes that stay in use.
- [Peaks](https://github.com/kubernetes-sigs/scheduler-plugins/tree/master/pkg/trimaran/peaks) is a scheduler plugin that favours the node where a pod is predicted to add the least power, while Joulie favours the node with the most power headroom and also caps node power.
- [Zeus](https://github.com/ml-energy/zeus) measures and optimizes the energy of deep learning workloads from within their own code, while Joulie works on the nodes and needs no change to that code.

## Add a project

Do you maintain or use a project that shares this goal? [Add it to this page](https://github.com/joulie-k8s/Joulie/edit/main/website/content/en/docs/mission.md) with a pull request: one sentence on what it does and how it differs from Joulie. If we describe your project wrongly, please correct us the same way.
