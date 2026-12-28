// Jenkinsfile — multibranch pipeline for arcana-cloud-go
// Mirrors the existing go-app-pipeline (single-branch job that polled SCM),
// adapted for multibranch + PR branches.
//
// Key differences from the legacy XML-embedded script:
//   * `checkout scm` (no hardcoded branch=main)        — supports every branch + every PR
//   * `pollSCM` trigger removed                        — Jenkins multibranch + GitHub webhook drive triggers
//   * "Push to Registry" + "Arch Qube Metrics" gated   — only main pushes to registry; PR builds stay local
//   * SonarQube runs WITHOUT pullrequest.* params      — Community Build rejects them; gate polled via API
//   * Build tag includes branch on non-main builds     — `pr-<changeId>` or `branch-<name>`
//
// Test plan for the pilot:
//   1. Multibranch job picks up `main` first       → should match legacy build output
//   2. Multibranch job picks up `renovate/*` PRs   → should run all stages except push
//   3. SonarQube quality gate polled via API        → build fails if gate != OK

pipeline {
    agent any

    options {
        // A normal run takes 30 minutes, and waiting for the shared locks counts as well.
        timeout(time: 60, unit: 'MINUTES')
        buildDiscarder(logRotator(numToKeepStr: '20', artifactNumToKeepStr: '1'))
        // PR builds: a newer push aborts the older build (frees executors + locks; Renovate PRs stacked 5 builds 2026-12-09).
        // main / release branches: abortPrevious=false -> queue, never cut a release/sign/push midway.
        disableConcurrentBuilds(abortPrevious: env.CHANGE_ID != null)
        timestamps()
    }

    environment {
        APP_NAME  = "go-app"
        REGISTRY  = "localhost:5000"
        IMAGE_TAG = "${REGISTRY}/arcana/${APP_NAME}"
        VERSION   = "1.0.0"
    }

    stages {
        stage("Checkout") {
            steps {
                checkout scm
                sh 'git log -1 --oneline'
                script {
                    echo "Branch: ${env.BRANCH_NAME ?: 'unknown'}"
                    echo "PR: ${env.CHANGE_ID ?: 'no'} (target: ${env.CHANGE_TARGET ?: 'n/a'})"
                }
            }
        }

        stage("Cleanup Old Images") {
            steps {
                sh '''
                    # keep only the previous build image (layer cache); the
                    # registry holds every build-N tag durably
                    docker images --format '{{.Repository}}:{{.Tag}}' \
                        | grep -E "^${IMAGE_TAG}:build-[0-9]+$" \
                        | sed 's/.*:build-//' | sort -rn | tail -n +2 \
                        | sed "s|^|${IMAGE_TAG}:build-|" \
                        | xargs -r docker rmi 2>/dev/null || true
                    # Stop leftover test containers
                    docker compose -f docker-compose.test.yml down \
                        --remove-orphans 2>/dev/null || true
                '''
            }
        }

        stage("Docker Compose Build") {
            steps {
                sh "VERSION=${VERSION} DOCKER_REGISTRY=${REGISTRY} docker compose -f docker-compose.ci.yml build"
                sh "docker tag ${IMAGE_TAG}:${VERSION} ${IMAGE_TAG}:build-${BUILD_NUMBER}"
                // Push build tag to the registry now, before the long integration/scan window,
                // so it survives even if host GC reclaims the local image mid-run (mirrors
                // arcana-cloud-springboot "Docker Compose Build").
                sh "docker push ${IMAGE_TAG}:build-${BUILD_NUMBER}"
                sh '''
                    # Branch in the name: BUILD_NUMBER restarts at 1 on every branch, so concurrent builds of
                    # two branches shared this name and one's `docker rm -f` removed the other's container.
                    COV_CTR="go-cov-tmp-$(printf '%s' "${BRANCH_NAME}-${BUILD_NUMBER}" | tr -c 'A-Za-z0-9_.-' '-')"
                    trap 'docker rm -fv "$COV_CTR" >/dev/null 2>&1 || true' EXIT
                    trap 'exit 143' TERM INT HUP
                    docker create --name "$COV_CTR" ${IMAGE_TAG}:${VERSION}
                    docker cp "$COV_CTR":/tmp/coverage.out coverage.out || true
                    docker rm -fv "$COV_CTR" || true
                '''
            }
        }

        // The opt-in image that can load native Go plugins: build it and the sample plugin, call the
        // plugin's route, check that an unlisted file is refused and that the default image says it
        // cannot load plugins. Only on PRs that touch what it depends on, so other builds do not pay.
        stage("Plugin Image") {
            when {
                beforeAgent true
                changeRequest()
                expression {
                    // Exit 1 = nothing relevant changed. If the diff cannot be computed, run the stage.
                    sh(returnStatus: true, script: '''
                        git fetch -q --no-tags origin "$CHANGE_TARGET" || exit 0
                        BASE=$(git merge-base FETCH_HEAD HEAD) || exit 0
                        git diff --name-only "$BASE" HEAD > .plugin-image-diff || exit 0
                        grep -qE "^(internal/(plugin|di|config)/|cmd/server/|go[.](mod|sum)$|Dockerfile[.]plugins$|scripts/plugin-image-smoke[.]sh$|Jenkinsfile$)" .plugin-image-diff
                    ''') != 1
                }
            }
            options { timeout(time: 12, unit: 'MINUTES') }
            steps {
                sh 'bash scripts/plugin-image-smoke.sh "${IMAGE_TAG}:build-${BUILD_NUMBER}"'
            }
        }

        stage("Integration: Layered gRPC") {
            // Serialize this repo's layered-compose stage: main + PR builds share
            // static compose project/network/container names and collide when concurrent.
            options { lock('ci-go-layered') }
            // The stack is brought up in "Layered gRPC smoke", reused by "DAST (observe)",
            // and torn down in this parent stage's post { always } (runs whether either fails).
            stages {
            stage("Layered gRPC smoke") {
            steps {
                sh '''
                        JENKINS_ID=$(hostname)
                        # Cleanup any leftover containers
                        GO_IMAGE=placeholder docker compose -p arcana-ci-go-grpc \
                            -f deployment/layered/docker-compose-ci-grpc.yml --profile integration \
                            down -v --rmi local --remove-orphans 2>/dev/null || true
                        # Per-run random credentials (never committed)
                        export CI_DB_ROOT_PASSWORD="$(openssl rand -hex 16)"
                        export CI_DB_PASSWORD="$(openssl rand -hex 16)"
                        export JWT_SECRET="$(openssl rand -hex 32)"
                        export GRPC_SHARED_SECRET="$(openssl rand -hex 32)"
                        # Start 3-layer gRPC stack
                        GO_IMAGE=${IMAGE_TAG}:build-${BUILD_NUMBER} \
                        docker compose -p arcana-ci-go-grpc \
                            -f deployment/layered/docker-compose-ci-grpc.yml up -d
                        # Connect Jenkins to compose network
                        docker network connect arcana-ci-go-net $JENKINS_ID 2>/dev/null || true
                        # Run smoke test via internal container name
                        bash scripts/integration-smoke-test.sh \
                            http://arcana-ci-go-controller:8090 grpc-layered 240
                        docker network disconnect arcana-ci-go-net $JENKINS_ID 2>/dev/null || true
                        # tests/integration on the same stack plus PostgreSQL and MongoDB. Same shell as
                        # `up`: it needs the credentials above. Fails on a failed or a skipped test.
                        GO_IMAGE=${IMAGE_TAG}:build-${BUILD_NUMBER} \
                        docker compose -p arcana-ci-go-grpc \
                            -f deployment/layered/docker-compose-ci-grpc.yml --profile integration \
                            run --rm -T --build integration-tests
                    '''
            }
            }
            stage("DAST (observe)") {
            // OBSERVE MODE: OWASP ZAP api-scan driven by the served OpenAPI document
            // (/api-docs/openapi.json) + safe-qube cross-account (IDOR) checks from
            // .safe-qube-authz.yaml against the live layered stack. Never fails the build:
            // any failure marks only this stage UNSTABLE. ZAP only ever targets this
            // throwaway CI stack. DinD: no workspace bind mounts — docker create + docker cp only.
            steps {
                catchError(buildResult: 'SUCCESS', stageResult: 'UNSTABLE') {
                withCredentials([usernamePassword(credentialsId: 'github-credentials', usernameVariable: 'SQ_GH_USER', passwordVariable: 'GITHUB_TOKEN')]) {
                    sh '''#!/bin/bash
                        set -euo pipefail
                        SFX=$(printf '%s' "${BRANCH_NAME}-${BUILD_NUMBER}" | tr -c 'A-Za-z0-9_.-' '-')
                        ZAP="arcana-dast-zap-$SFX"; SQ="arcana-dast-sq-$SFX"
                        trap 'docker rm -fv "$ZAP" "$SQ" >/dev/null 2>&1 || true' EXIT
                        # sh skips the EXIT trap when Jenkins stops the step (abort, timeout): make TERM a normal exit
                        trap 'exit 143' TERM INT HUP
                        docker rm -fv "$ZAP" "$SQ" >/dev/null 2>&1 || true
                        NET=arcana-ci-go-net
                        TARGET=http://arcana-ci-go-controller:8090
                        ZAP_IMG=zaproxy/zap-stable:2.16.1
                        SQ_IMG="arcana.boo/arcana/safe-qube:$(tr -d '[:space:]' < tools/safe-qube-dast.version)"
                        docker image inspect "$SQ_IMG" >/dev/null 2>&1 || docker pull -q "$SQ_IMG" >/dev/null
                        rm -rf safe-qube-dast-reports && mkdir -p safe-qube-dast-reports
                        docker create --name "$ZAP" --network "$NET" -v /zap/wrk "$ZAP_IMG" \
                            zap-api-scan.py -t "$TARGET/api-docs/openapi.json" -f openapi -J zap.json -I -T 10 \
                            -z "-config scanner.maxScanDurationInMins=8" >/dev/null
                        docker run --rm -u 0 --volumes-from "$ZAP" --entrypoint chown "$ZAP_IMG" zap:zap /zap/wrk
                        docker start -a "$ZAP" || true
                        docker cp "$ZAP":/zap/wrk/zap.json safe-qube-dast-reports/zap.json
                        docker create --name "$SQ" --network "$NET" -v /src -v /output "$SQ_IMG" \
                            dast --target "$TARGET" --src /src --zap-report /src/zap.json --ci \
                            --format json,markdown,sarif,pr-comment -o /output >/dev/null
                        docker cp .safe-qube-authz.yaml "$SQ":/src/.safe-qube-authz.yaml
                        docker cp safe-qube-dast-reports/zap.json "$SQ":/src/zap.json
                        set +e
                        docker start -a "$SQ"
                        SQ_RC=$?
                        set -e
                        docker cp "$SQ":/output/. safe-qube-dast-reports/ 2>/dev/null || true
                        if [ -n "${CHANGE_ID:-}" ]; then
                            SQ_REPO=$(printf '%s' "${CHANGE_URL:-}" | sed -E 's#https://github.com/([^/]+/[^/]+)/pull/.*#\\1#')
                            docker run --rm -e GITHUB_TOKEN --volumes-from "$SQ" "$SQ_IMG" \
                                pr-comment /output/safe-qube-pr-comment.md --repo "$SQ_REPO" --pr "$CHANGE_ID" || true
                        fi
                        exit $SQ_RC
                    '''
                }
                }
            }
            post {
                always {
                    archiveArtifacts artifacts: 'safe-qube-dast-reports/**', allowEmptyArchive: true
                }
            }
            }
            }
            post {
                always {
                    sh '''
                        docker network disconnect arcana-ci-go-net $(hostname) 2>/dev/null || true
                        GO_IMAGE=placeholder docker compose -p arcana-ci-go-grpc \
                            -f deployment/layered/docker-compose-ci-grpc.yml --profile integration \
                            down -v --rmi local --remove-orphans 2>/dev/null || true
                    '''
                }
            }
        }

        stage("Integration: K8s gRPC") {
            // Serialize ALL kind/k8s stages host-wide: concurrent kind clusters
            // OOM-killed image imports on the 24G shared host (exit 137).
            options { lock('ci-kind-global') }
            steps {
                sh '''#!/bin/bash
                        export PATH="/var/jenkins_home/bin:${PATH}"
                        kind version || { echo "kind not found"; exit 1; }
                        bash scripts/kind-smoke-test.sh "${IMAGE_TAG}:build-${BUILD_NUMBER}" grpc 480
                    '''
            }
            post {
                always {
                    sh '''#!/bin/bash
                        export PATH="/var/jenkins_home/bin:${PATH}"
                        kind get clusters 2>/dev/null | grep arcana-ci | while read cl; do
                          kind delete cluster --name "$cl" 2>/dev/null || true
                        done
                    '''
                }
            }
        }

        stage("SonarQube Analysis") {
            steps {
                withSonarQubeEnv('SonarQube') {
                    sh """sonar-scanner \
                      -Dsonar.projectKey=go-app \
                      -Dsonar.projectName="Go App" \
                      -Dsonar.sources=. \
                      -Dsonar.exclusions=vendor/**,*_test.go,internal/testutil/mocks/**,internal/jobs/scheduler/scheduler.go,api/proto/pb/**,**/*.pb.go \
                      -Dsonar.text.inclusions.activate=false \
                      -Dsonar.scm.disabled=true \
                      -Dsonar.go.coverage.reportPaths=coverage.out"""
                    sh '''
                        set -e
                        # Not in the log, and to curl through stdin: arguments are visible to other processes.
                        set +x
                        TOKEN="${SONAR_AUTH_TOKEN:-$SONAR_TOKEN}"
                        RT=.scannerwork/report-task.txt
                        [ -f "$RT" ] || { echo "report-task.txt missing"; exit 1; }
                        CE_TASK_ID=$(grep '^ceTaskId=' "$RT" | cut -d= -f2-)
                        ANALYSIS_ID=""
                        for i in $(seq 1 60); do
                            RESP=$(printf 'user = "%s:"\\n' "$TOKEN" | curl -s -K - "$SONAR_HOST_URL/api/ce/task?id=$CE_TASK_ID")
                            ST=$(echo "$RESP" | grep -o '"status":"[A-Z_]*"' | head -1 | cut -d'"' -f4)
                            echo "  CE status: ${ST:-?} (try $i)"
                            if [ "$ST" = "SUCCESS" ]; then ANALYSIS_ID=$(echo "$RESP" | grep -o '"analysisId":"[^"]*"' | head -1 | cut -d'"' -f4); break;
                            elif [ "$ST" = "FAILED" ] || [ "$ST" = "CANCELED" ]; then echo "CE $ST"; exit 1; fi
                            sleep 5
                        done
                        [ -n "$ANALYSIS_ID" ] || { echo "CE timeout"; exit 1; }
                        GATE=$(printf 'user = "%s:"\\n' "$TOKEN" | curl -s -K - "$SONAR_HOST_URL/api/qualitygates/project_status?analysisId=$ANALYSIS_ID")
                        GST=$(echo "$GATE" | grep -o '"status":"[A-Z]*"' | head -1 | cut -d'"' -f4)
                        echo "Quality gate: ${GST:-UNKNOWN}"
                        if [ "$GST" != "OK" ]; then echo "$GATE"; exit 1; fi
                    '''
                }
            }
        }

        stage("Safe Qube") {
            // safe-qube (jrjohn/arcana-safe-qube): secrets, dependency CVEs, container/IaC config and
            // Arcana rules. BLOCKING MODE (P3): critical = build fails; below threshold only = UNSTABLE;
            // the report is archived either way. Same DinD-safe shape as Architecture Qube below.
            steps {
                withCredentials([usernamePassword(credentialsId: 'github-credentials', usernameVariable: 'SQ_GH_USER', passwordVariable: 'GITHUB_TOKEN')]) {
                script {
                    def sqRc = sh(returnStatus: true, script: """
                        SQ="arcana-safe-qube-\$(printf '%s' "\${BRANCH_NAME}-\${BUILD_NUMBER}" | tr -c 'A-Za-z0-9_.-' '-')"
                        trap 'docker rm -fv "\$SQ" >/dev/null 2>&1 || true' EXIT
                        trap 'exit 143' TERM INT HUP
                        docker rm -fv "\$SQ" 2>/dev/null || true
                        # Pinned in tools/safe-qube.version; NO :latest fallback (an unpinned image would
                        # change the verdict without a commit here).
                        SQ_IMG="arcana.boo/arcana/safe-qube:\$(tr -d '[:space:]' < tools/safe-qube.version)"
                        docker image inspect "\$SQ_IMG" >/dev/null 2>&1 || docker pull -q "\$SQ_IMG" >/dev/null \\
                            || { echo "\$SQ_IMG not pullable — NOT a pass"; exit 1; }
                        docker create --name "\$SQ" -v /src -v /output "\$SQ_IMG" \\
                            scan /src --framework cloud-go --ci --format json,markdown,sarif,pr-comment -o /output >/dev/null
                        tar --exclude=./.git --exclude=./target --exclude=./node_modules --exclude=./build \\
                            --exclude=./.gradle --exclude=./coverage --exclude=./.scannerwork \\
                            --exclude=./arch-qube-reports --exclude=./safe-qube-reports \\
                            -C . -cf - . | docker cp - "\$SQ":/src
                        set +e
                        docker start -a "\$SQ"
                        SQ_RC=\$?
                        set -e
                        mkdir -p safe-qube-reports
                        docker cp "\$SQ":/output/. safe-qube-reports/ 2>/dev/null || true
                        # PR builds: one summary comment on the PR (edited on each build). Token via env NAME only.
                        if [ -n "\${CHANGE_ID:-}" ]; then
                            SQ_REPO=\$(printf '%s' "\${CHANGE_URL:-}" | sed -E 's#https://github.com/([^/]+/[^/]+)/pull/.*#\\1#')
                            docker run --rm -e GITHUB_TOKEN --volumes-from "\$SQ" "\$SQ_IMG" \\
                                pr-comment /output/safe-qube-pr-comment.md --repo "\$SQ_REPO" --pr "\$CHANGE_ID" || true
                        fi
                        exit \$SQ_RC
                    """)
                    archiveArtifacts artifacts: 'safe-qube-reports/**', allowEmptyArchive: true
                    // BLOCKING (P3): a critical finding, or a scan that could not run, fails the build;
                    // below threshold without a critical is a warning (UNSTABLE). Exit codes: safe-qube 0.6.0.
                    if (sqRc == 3) {
                        // stage-only warning: a build marked UNSTABLE is reported to GitHub as a FAILED check
                        catchError(buildResult: 'SUCCESS', stageResult: 'UNSTABLE') {
                            error('safe-qube: below threshold (no critical) — see safe-qube-reports')
                        }
                    } else if (sqRc != 0) {
                        error("safe-qube: critical finding or scan failure (exit ${sqRc}) — see safe-qube-reports")
                    }
                }
                }
            }
        }

        stage("Architecture Qube") {
            steps {
                sh '''
                    # Branch in the name: BUILD_NUMBER restarts at 1 on every branch, so two branches building
                    # at once used the same name and one's `docker rm -f` deleted the other's container
                    # (arcana-ios PR-14/PR-15, 2026-09-30: "destination ...:/src must be a directory").
                    AQ="arcana-arch-qube-go-$(printf '%s' "${BRANCH_NAME}-${BUILD_NUMBER}" | tr -c 'A-Za-z0-9_.-' '-')"
                    trap 'docker rm -fv "$AQ" >/dev/null 2>&1 || true' EXIT
                    trap 'exit 143' TERM INT HUP
                    docker rm -fv "$AQ" 2>/dev/null || true
                    # Version pinned in tools/arch-qube.version (shared with tools/arch-check.sh).
                    # ghcr.io first (public, multi-arch), then arcana.boo. NO :latest fallback:
                    # an unpinned image changes the verdict without a commit in this repo.
                    AQ_VER="$(tr -d '[:space:]' < tools/arch-qube.version)"
                    AQ_IMG=""
                    for c in "ghcr.io/jrjohn/arch-qube:$AQ_VER" "arcana.boo/arcana/arch-qube:$AQ_VER"; do
                        if docker image inspect "$c" >/dev/null 2>&1 || docker pull -q "$c" >/dev/null 2>&1; then AQ_IMG="$c"; break; fi
                    done
                    [ -n "$AQ_IMG" ] || { echo "arch-qube $AQ_VER image not pullable from ghcr.io or arcana.boo — NOT a pass"; exit 1; }
                    docker create --name "$AQ" --network devops_default \
                        -v /src -v /output \
                        "$AQ_IMG" \
                        scan /src --framework go --no-ai --ci \
                        --format json,markdown -o /output --threshold 90 || exit 1
                    tar --exclude=./.git --exclude=./arch-qube-reports -C . -cf - . \
                        | docker cp - "$AQ":/src || exit 1
                    # sh runs with -e: without set +e a failing scan aborts before the reports are copied out.
                    set +e
                    docker start -a "$AQ"
                    AQ_RC=$?
                    set -e
                    mkdir -p arch-qube-reports
                    docker cp "$AQ":/output/. arch-qube-reports/ 2>/dev/null || true
                    docker rm -fv "$AQ" 2>/dev/null || true
                    exit $AQ_RC
                '''
            }
        }

        stage("Image Info") {
            steps {
                sh "docker images --format 'table {{.Repository}}:{{.Tag}}\\t{{.Size}}' | grep ${APP_NAME} || true"
            }
        }

        stage("Push to Registry") {
            // Only push from main branch builds. PR builds keep the image local
            // for integration tests but don't pollute the registry with PR tags.
            when { branch 'main' }
            steps {
                // Derive the release tag from the registry-durable build-N image.
                // The local :${VERSION} tag may have been reclaimed by host GC during
                // the long build window (build-N is already pushed in Docker Compose
                // Build), so pull build-N back, re-tag, and push the release tag.
                sh "docker pull ${IMAGE_TAG}:build-${BUILD_NUMBER}"
                sh "docker tag ${IMAGE_TAG}:build-${BUILD_NUMBER} ${IMAGE_TAG}:${VERSION}"
                sh "docker push ${IMAGE_TAG}:${VERSION}"
            }
        }

        // Supply chain: sign what was just pushed, BY DIGEST (a tag can be re-pointed;
        // a digest cannot), key-pair cosign, no Rekor upload (private registry, offline
        // verify). Then verify against the COMMITTED public key deployment/cosign.pub
        // (not one derived from the private key) - that verify is a hard gate: if it
        // fails the build fails, so nothing is ever deployed from an image this repo's
        // published key cannot vouch for. Missing credentials -> UNSTABLE (observe mode),
        // never a silent green. Template: arcana-cloud-rust docs/image-signing.md.
        stage("Sign Image") {
            when { branch 'main' }
            environment {
                COSIGN_IMAGE = "gcr.io/projectsigstore/cosign:v2.4.1@sha256:b03690aa52bfe94054187142fba24dc54137650682810633901767d8a3e15b31"
            }
            steps {
                script {
                    try {
                        withCredentials([
                            file(credentialsId: 'cosign-private-key', variable: 'COSIGN_KEY_FILE'),
                            string(credentialsId: 'cosign-password', variable: 'COSIGN_PASSWORD')
                        ]) {
                            sh '''
                                set -eu
                                REF=$(docker inspect --format '{{range .RepoDigests}}{{println .}}{{end}}' "${IMAGE_TAG}:${VERSION}" | grep "^${IMAGE_TAG}@sha256:" | head -1 || true)
                                [ -n "$REF" ] || { echo "no registry digest for ${IMAGE_TAG}:${VERSION}"; exit 1; }
                                echo "signing $REF"
                                # cosign image is distroless (no shell) and this DinD agent has no
                                # workspace bind mounts: ship the key in as a tar via docker cp.
                                KD=$(mktemp -d); C=; trap 'rm -rf "$KD"; [ -z "$C" ] || docker rm -fv "$C" >/dev/null 2>&1 || true' EXIT
                                trap 'exit 143' TERM INT HUP
                                mkdir "$KD/k"; cp "$COSIGN_KEY_FILE" "$KD/k/cosign.key"; chmod 755 "$KD/k"; chmod 644 "$KD/k/cosign.key"
                                cp deployment/cosign.pub "$KD/k/cosign.pub"; chmod 644 "$KD/k/cosign.pub"
                                cosign() {
                                    C=$(docker create --network host -e COSIGN_PASSWORD "$COSIGN_IMAGE" "$@")
                                    rc=0
                                    { tar --no-xattrs -C "$KD" -cf - k | docker cp - "$C":/; } || rc=$?
                                    [ $rc -ne 0 ] || docker start -a "$C" || rc=$?
                                    docker rm -f "$C" >/dev/null 2>&1 || true
                                    return $rc
                                }
                                cosign sign --yes --tlog-upload=false --key /k/cosign.key "$REF"
                                # hard gate: must verify with the committed deployment/cosign.pub
                                cosign verify --insecure-ignore-tlog=true --key /k/cosign.pub "$REF" >/dev/null \
                                    || { echo "SIGNATURE GATE FAILED: $REF does not verify against deployment/cosign.pub"; exit 1; }
                                echo "verified signature on $REF against deployment/cosign.pub"
                            '''
                        }
                    } catch (org.jenkinsci.plugins.credentialsbinding.impl.CredentialNotFoundException e) {
                        unstable("image NOT signed: Jenkins credentials cosign-private-key / cosign-password missing (observe mode)")
                    }
                }
            }
        }

        stage("Arch Qube Metrics") {
            // Metrics script writes to shared report dir, only run for main.
            when { branch 'main' }
            steps {
                catchError(buildResult: 'SUCCESS', stageResult: 'SUCCESS') {
                    sh "bash /data/projects/_scripts/arch-qube-metrics.sh \$(pwd) arcana-cloud-go || true"
                }
            }
        }
    }

    post {
        success {
            echo "Pipeline SUCCESS - ${APP_NAME}:${VERSION} branch=${env.BRANCH_NAME ?: '?'} pr=${env.CHANGE_ID ?: 'no'}"
            sh '''
                # self-clean: keep only THIS build's image locally; previous
                # build-N tags stay pullable from the registry
                docker images --format '{{.Repository}}:{{.Tag}}' \
                    | grep -E "^${IMAGE_TAG}:build-[0-9]+$" \
                    | grep -v ":build-${BUILD_NUMBER}$" \
                    | xargs -r docker rmi 2>/dev/null || true
            '''
        }
        failure { echo "Pipeline FAILED - branch=${env.BRANCH_NAME ?: '?'} pr=${env.CHANGE_ID ?: 'no'}" }
        always  { echo "Build number ${BUILD_NUMBER} done" }
    }
}
