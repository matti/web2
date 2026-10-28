package main

import (
	"reflect"
	"testing"
)

func TestTLSRunArgsForwardsHostVarsAndMountsCertDirs(t *testing.T) {
	certDir, localCA := t.TempDir(), t.TempDir()
	for _, k := range tlsEnvVars {
		t.Setenv(k, "")
	}
	t.Setenv("SSL_CERT_DIR", certDir)
	t.Setenv("SSL_CERT_FILE", certDir+"/ca.crt")
	oldLocalCA := localCADir
	localCADir = localCA
	t.Cleanup(func() { localCADir = oldLocalCA })

	got := tlsRunArgs()

	want := []string{
		"-e", "SSL_CERT_FILE=" + certDir + "/ca.crt",
		"-e", "SSL_CERT_DIR=" + certDir,
		"-v", certDir + ":" + certDir + ":ro",
		"-v", localCA + ":" + localCA + ":ro",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("args = %v, want %v", got, want)
	}
}

func TestTLSRunArgsEmptyWhenHostHasNoTLSConfig(t *testing.T) {
	for _, k := range tlsEnvVars {
		t.Setenv(k, "")
	}
	oldLocalCA := localCADir
	localCADir = t.TempDir() + "/missing"
	t.Cleanup(func() { localCADir = oldLocalCA })

	if got := tlsRunArgs(); len(got) != 0 {
		t.Errorf("args = %v, want none", got)
	}
}

func TestDockerBuildArgsPassesLocalCAsAsBuildContext(t *testing.T) {
	localCA := t.TempDir()
	oldLocalCA := localCADir
	localCADir = localCA
	t.Cleanup(func() { localCADir = oldLocalCA })

	got := dockerBuildArgs("/src/docker/Dockerfile", "/src")

	want := []string{"build", "-t", image, "-f", "/src/docker/Dockerfile", "--build-context", "hostca=" + localCA, "/src"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("args = %v, want %v", got, want)
	}
}

func TestDockerBuildArgsOmitsBuildContextWithoutLocalCAs(t *testing.T) {
	oldLocalCA := localCADir
	localCADir = t.TempDir() + "/missing"
	t.Cleanup(func() { localCADir = oldLocalCA })

	got := dockerBuildArgs("/src/docker/Dockerfile", "/src")

	want := []string{"build", "-t", image, "-f", "/src/docker/Dockerfile", "/src"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("args = %v, want %v", got, want)
	}
}
