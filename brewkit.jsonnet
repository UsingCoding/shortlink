local project = import 'brewkit/project.libsonnet';

local appIDs = [
    'shortlink'
];

local oapiFiles = [
    'api/server/admin/admin.yaml',
    'api/server/shortlink/shortlink.yaml',
];

project.project(appIDs, oapiFiles)