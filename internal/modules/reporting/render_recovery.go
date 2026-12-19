package reporting

// retainRenderFiles adds stored files to a recovered render result, taking
// each file's release requirement from the manifest.
func retainRenderFiles(files []RenderBundleFile, result *RenderedRelease) {
	declared := map[string]RenderBundleManifestFile{}
	for _, f := range result.RenderBundle.Manifest.Files {
		declared[f.Path] = f
	}
	for _, f := range files {
		f.RequiredForRelease = declared[f.Path].RequiredForRelease
		result.RenderBundle.Files = append(result.RenderBundle.Files, f)
		if f.Role == renderBundleRoleTokenManifest {
			result.Redaction.TokenManifestJSON = f.Bytes
		}
	}
	if result.RenderBundle.Manifest.TokenManifestSHA256 != nil {
		result.Redaction.TokenManifestSHA256 = *result.RenderBundle.Manifest.TokenManifestSHA256
	}
}
