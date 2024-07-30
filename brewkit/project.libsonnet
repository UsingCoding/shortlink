local images = import "images.libsonnet";
local schemas = import "schemas.libsonnet";

local cache = std.native("cache");
local copy = std.native("copy");
local copyFrom = std.native("copyFrom");

// External cache for go compiler, go mod, golangci-lint
local gocache = [
    cache("go-build", "/app/cache"),
    cache("go-mod", "/go/pkg/mod"),
];

// Sources which will be tracked for changes
local gosources = [
    "go.mod",
    "go.sum",
    "api",
    "cmd",
    "pkg",
];

{
    // Function that generate project build definitions, including code generating, app compilation and e.t.c
    project(appIDs, oapiFiles):: {
        apiVersion: "brewkit/v1",

        targets: {
            all: ["oapigenerate", "modules", "build", "test", "check"],

            build: [appID for appID in appIDs],

            gobase: {
                from: images.gobuilder,
                workdir: "/app",
                env: {
                    GOCACHE: "/app/cache/go-build",
                    CGO_ENABLED: "0",
                },
                copy: copyFrom(
                    "gosources",
                    "/app",
                    "/app"
                ),
            },
        } + {
            [appID]: {
                from: "gobase",
                workdir: "/app",
                cache: gocache,
                dependsOn: ["modules"],
                command: "go build -trimpath -v -o ./bin/" + appID + " ./cmd/" + appID,
                output: {
                    artifact: "/app/bin/" +  appID,
                    "local": "./bin",
                },
            }
            for appID in appIDs // expand build target for each appID
        } + {
            gosources: {
                from: "scratch",
                workdir: "/app",
                copy: [copy(source, source) for source in gosources]
            },

            modules: ["gotidy", "modulesvendor"],

            gotidy: {
                from: "gobase",
                workdir: "/app",
                cache: gocache,
                env: {
                    GOPRIVATE: "gitea.xscloud.ru",
                },
                copy: [
                    copyFrom(
                        'preparessh',
                        '/root/.ssh',
                        '/root/.ssh'
                    ),
                ],
                ssh: {},
                command: '
                    git config --global --add url."git@gitea.xscloud.ru:".insteadOf "https://gitea.xscloud.ru/" &&
                    go mod tidy
                ',
                output: {
                    artifact: "/app/go.*",
                    "local": ".",
                },
            },

            oapigenerate: schemas.generateOPENApi(oapiFiles),

            check: {
                from: images.golangcilint,
                workdir: "/app",
                cache: gocache,
                env: {
                    GOCACHE: "/app/cache/go-build",
                    GOLANGCI_LINT_CACHE: "/app/cache/go-build",
                },
                copy: [
                    copy(".golangci.yml", ".golangci.yml"),
                    copyFrom(
                        "gosources",
                        "/app",
                        "/app"
                    ),
                ],
                command: "golangci-lint run",
            },

            // export local copy of dependencies for ide index
            modulesvendor: {
                from: "gotidy",
                workdir: "/app",
                cache: gocache,
                command: "go mod vendor",
                output: {
                    artifact: "/app/vendor",
                    "local": "vendor",
                },
            },

            test: {
                from: "gobase",
                workdir: "/app",
                cache: gocache,
                command: "go test ./...",
            },

            preparessh: {
                from: images.gobuilder,
                workdir: "/app",
                ssh: {},
                command: '
                    mkdir -p -m 0700 ~/.ssh &&
                    ssh-keyscan -H gitea.xscloud.ru >> ~/.ssh/known_hosts
                '
            }
        },
    },
}
