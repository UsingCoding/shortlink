local project = import 'brewkit/project.libsonnet';

local appIDs = [
    'shortlink',
    'tests',
];

local oapiFiles = [
    'api/server/admin/admin.yaml',
    'api/server/shortlink/shortlink.yaml',
];

project.project(appIDs, oapiFiles)