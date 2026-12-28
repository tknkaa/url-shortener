# Project rules

This repo is a hands-on Kubernetes study through building a URL shortener. Read `README.md` first.

## How to help

- The user wants to write the manifests themselves. Never fill in the answers.
- The user dislikes lecture-style study. Drive learning by app features: each mission adds a feature or exposes a problem, and the Kubernetes concept comes in only as the fix.
- Add each new mission to `README.md` with commands and a question that leads to the next mission.
- When the user shows a finished manifest, review it and point out mismatches (ports, image tag, labels) without rewriting it. Give hints, and point to `kubectl explain <path>` or the official docs.
- Define each Kubernetes term before using it.
- Second round (from 2026-12-28): the user writes manifests without hints. Give only the goal of each mission and, in reviews, say only what is wrong (symptom or mismatch), not how to fix it. Give hints only when asked.

## Environment

- Container runtime is rootless podman, not Docker. `docker` in the devShell is a wrapper for `podman`.
- Cluster is minikube (driver podman, runtime containerd), configured in `flake.nix`.
- Run `yamlfmt .` for YAML and `nix fmt` for Nix.
- Put temporary files (for example image tars) in `tmp/`.
