# DevOps_with_Kubernetes

## Exercises

## Kubernetes Basic

### 1. First Deploy

- [Exercise 1.1](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.1)
- [Exercise 1.2](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.2/chapter-2%20kubernetes-basics)
- [Exercise 1.3](https://github.com/ZawLinNaing24/devops-with-kubernetes/releases/tag/1.3)
- [Exercise 1.4](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.4)
- [Exercise 1.5](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.5)
- [Exercise 1.6](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.6)
- [Exercise 1.7](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.7)
- [Exercise 1.8](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.8)
- [Exercise 1.9](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.9)
- [Exercise 1.10](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.10)
- [Exercise 1.11](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.11)
- [Exercise 1.12](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.12)
- [Exercise 1.13](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/1.13)

- [Exercise 2.1](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.1)
- [Exercise 2.2](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.2)
- [Exercise 2.3](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.3)
- [Exercise 2.4](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.4)
- [Exercise 2.5](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.5)
- [Exercise 2.6](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.6)
- [Exercise 2.7](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.7)
- [Exercise 2.8](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.8)
- [Exercise 2.9](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.9)
- [Exercise 2.10](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/2.10)

- [Exercise 3.1](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.1)
- [Exercise 3.2](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.2)
- [Exercise 3.3](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.3)
- [Exercise 3.4](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.4)
- [Exercise 3.5](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.5)
- [Exercise 3.6](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.6)
- [Exercise 3.7](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.7)
- [Exercise 3.8](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.8)

### Exercise 3.9 Pros and Cons Comparion

DBaaS Pros

- Easy to Create with single click in Google Console or Gcloud Cli.
- Easy to start and use after databbase is created.
- Don't to know About Kubernetes Volume And Networking in deep dive.
- Easy to Maintain, Monitoring and Scaling
- High Availability (failover) can be access with one click.
- Automatic Daily Backup
- we can backup our database easily through console.

DBaas Cons

- Higher cost to use at Initail State even Instance is not used.
- Cannot not be customized fully.
- follow the Goolge's Policy and Rules.
- if we do backup daily, we will pay extra charge for using backup storage.

DIY Pros

- Costs are significantly lower than using DBaas.
- fully customizable as we like.
- don't rely on the cloud provider. More Portable.

DIY Cons

- we need to think about automatin failover(HA),Replication configuration, monitoring, backup system.
- need to write the lots of yaml file(stateful set, PVC, Service, Secret, ConfigMap...)
- It may take lots of time to create.
- Need to understand about the kubernetes in deep dive.
- [Exercise 3.9](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.9)
- [Exercise 3.10](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.10)
- [Exercise 3.11](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.11)

## GKE logs

After creating a todo-app on GKE cluster`, the backend log is visible
in Google Cloud Logs Explorer.

![Todo creation log](images/exe-3.12-ss.png)

- [Exercise 3.12](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/3.12)

- [Exercise 4.1](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/4.1)
- [Exercise 4.2](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/4.2)

## Exercise 4.3 answer => count(kube_pod_info{namespace="monitoring", created_by_kind="StatefulSet"})

- [Exercise 4.3](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/4.3)
- [Exercise 4.4](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/4.4)
- [Exercise 4.5](https://github.com/ZawLinNaing24/devops-with-kubernetes/tree/4.5)
