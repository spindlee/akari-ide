package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Extension struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type extensionManifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

var extensionIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

func extensionRoot() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "akari-ide", "extensions"), nil
}

func loadExtension(path string) (extensionManifest, error) {
	data, err := os.ReadFile(filepath.Join(path, "extension.json"))
	if err != nil {
		return extensionManifest{}, err
	}
	var manifest extensionManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return extensionManifest{}, err
	}
	if !extensionIDPattern.MatchString(manifest.ID) || manifest.Name == "" || manifest.Version == "" {
		return extensionManifest{}, errors.New("extension manifest needs a valid id, name, and version")
	}
	return manifest, nil
}

func (a *App) ListExtensions() ([]Extension, error) {
	root, err := extensionRoot()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return []Extension{}, nil
	}
	if err != nil {
		return nil, err
	}
	settings, err := a.GetSettings()
	if err != nil {
		return nil, err
	}
	result := make([]Extension, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifest, err := loadExtension(filepath.Join(root, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read installed extension %s: %w", entry.Name(), err)
		}
		if entry.Name() != manifest.ID {
			return nil, fmt.Errorf("installed extension folder %s does not match manifest id %s", entry.Name(), manifest.ID)
		}
		result = append(result, Extension{
			ID: manifest.ID, Name: manifest.Name, Version: manifest.Version,
			Description: manifest.Description, Enabled: settings.Extensions[manifest.ID],
		})
	}
	return result, nil
}

func (a *App) InstallExtension(source string) error {
	manifest, err := loadExtension(source)
	if err != nil {
		return fmt.Errorf("read extension manifest: %w", err)
	}
	root, err := extensionRoot()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return err
	}
	destination := filepath.Join(root, manifest.ID)
	sourceAbsolute, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	destinationAbsolute, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	relativeDestination, err := filepath.Rel(sourceAbsolute, destinationAbsolute)
	if err != nil {
		return err
	}
	if relativeDestination == "." ||
		(relativeDestination != ".." &&
			!strings.HasPrefix(relativeDestination, ".."+string(filepath.Separator))) {
		return errors.New("extension destination cannot be inside the source folder")
	}
	if _, err := os.Lstat(destination); err == nil {
		return errors.New("extension is already installed")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := copyExtension(source, destination); err != nil {
		_ = os.RemoveAll(destination)
		return err
	}
	settings, err := a.GetSettings()
	if err != nil {
		_ = os.RemoveAll(destination)
		return err
	}
	settings.Extensions[manifest.ID] = false
	if err := a.SaveSettings(settings); err != nil {
		_ = os.RemoveAll(destination)
		return err
	}
	return nil
}

func copyExtension(source, destination string) error {
	var copiedBytes int64
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("extension contains a symbolic link: %s", path)
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("extension contains unsupported file: %s", path)
		}
		copiedBytes += info.Size()
		if copiedBytes > 50*1024*1024 {
			return errors.New("extension exceeds the 50 MB size limit")
		}
		return copyExtensionFile(path, target)
	})
	return err
}

func copyExtensionFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func (a *App) SetExtensionEnabled(id string, enabled bool) error {
	if !extensionIDPattern.MatchString(id) {
		return errors.New("invalid extension id")
	}
	root, err := extensionRoot()
	if err != nil {
		return err
	}
	manifest, err := loadExtension(filepath.Join(root, id))
	if err != nil {
		return fmt.Errorf("extension is not installed: %w", err)
	}
	if manifest.ID != id {
		return errors.New("extension id does not match installed folder")
	}
	settings, err := a.GetSettings()
	if err != nil {
		return err
	}
	settings.Extensions[id] = enabled
	return a.SaveSettings(settings)
}

func (a *App) RemoveExtension(id string) error {
	if !extensionIDPattern.MatchString(id) {
		return errors.New("invalid extension id")
	}
	root, err := extensionRoot()
	if err != nil {
		return err
	}
	manifest, err := loadExtension(filepath.Join(root, id))
	if err != nil {
		return fmt.Errorf("extension is not installed: %w", err)
	}
	if manifest.ID != id {
		return errors.New("extension id does not match installed folder")
	}
	if err := os.RemoveAll(filepath.Join(root, id)); err != nil {
		return err
	}
	settings, err := a.GetSettings()
	if err != nil {
		return err
	}
	delete(settings.Extensions, id)
	return a.SaveSettings(settings)
}
