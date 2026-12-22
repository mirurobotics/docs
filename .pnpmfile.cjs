function readPackage(manifest) {
  if (manifest.name === "tstools") {
    delete manifest.bundleDependencies;
  }
  return manifest;
}

module.exports = { hooks: { readPackage } };
