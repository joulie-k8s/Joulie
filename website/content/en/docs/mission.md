---
title: "Mission and Related Projects"
linkTitle: "Mission and Related Projects"
weight: 50
---

Our main goal is to contribute to sustainability in the cloud. This is our founding motivation, our mission, and the reason we are developing Joulie.

To attain this goal, we also want to share the projects that pursue it with us. We encourage you to have a look at them: they address the problem in a slightly different way, and may be useful for you.

## Related projects

- <a href="https://github.com/sustainable-computing-io/kepler" target="_blank" rel="noopener">Kepler</a> measures the energy used by containers, pods and nodes, while Joulie acts on such measurements, [Kepler's included]({{< relref "/docs/architecture/telemetry.md#the-queries" >}}).
- <a href="https://github.com/geopm/geopm" target="_blank" rel="noopener">GEOPM</a> lets users and administrators read and tune the power settings of a Linux host for the application it runs, while Joulie sets power caps from one policy for the whole Kubernetes cluster.
- <a href="https://github.com/kube-green/kube-green" target="_blank" rel="noopener">kube-green</a> shuts down workloads when nobody needs them, such as development environments at night, while Joulie manages the power of the nodes that stay in use.
- <a href="https://github.com/kubernetes-sigs/scheduler-plugins/tree/master/pkg/trimaran/peaks" target="_blank" rel="noopener">Peaks</a> is a scheduler plugin that favours the node where a pod is predicted to add the least power, while Joulie favours the node with the most power headroom and also caps node power.
- <a href="https://github.com/ml-energy/zeus" target="_blank" rel="noopener">Zeus</a> measures and optimizes the energy of deep learning workloads from within their own code, while Joulie works on the nodes and needs no change to that code.
- <a href="https://github.com/elevated-systems/compute-gardener-scheduler" target="_blank" rel="noopener">Compute Gardener Scheduler</a> uses carbon intensity and time-of-use pricing to schedule jobs at the most carbon-efficient and cost-effective time.

## Add a project

Do you maintain or use a project that shares this goal? [Add it to this page](https://github.com/joulie-k8s/Joulie/edit/main/website/content/en/docs/mission.md) with a pull request.
