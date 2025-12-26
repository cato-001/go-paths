package gopath

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gofrs/uuid"
)

type UserPaths struct {
	appname string

	configHome string
	cacheHome string
	dataHome string
	stateHome string
	runtimeDir string
}

type context struct {
	homeDir string
	isWindows bool
}

var ctx = context{}

func init() {
	usr, err := user.Current()
	if err != nil {
		panic("Cannot get the current user:\n\n" + err.Error())
	}
	ctx.homeDir = usr.HomeDir

	ctx.isWindows = runtime.GOOS == "windows"
}

func NewUserPaths(appname string) (UserPaths, error) {
	runtimeDir, err := getUserRuntimeDir()
	if err != nil {
		return UserPaths{}, err
	}
	userPaths := UserPaths{
		appname: appname,
		configHome: expandHome(getUserConfigHome(appname)),
		cacheHome: expandHome(getUserCacheHome(appname)),
		dataHome: expandHome(getUserDataHome(appname)),
		stateHome: expandHome(getUserStateHome(appname)),
		runtimeDir: expandHome(runtimeDir),
	}
	return userPaths, nil
}

func getUserConfigHome(appname string) string {
	if ctx.isWindows {
		return filepath.Join("$HOME/AppData/Local", appname, "Config")
	}

	configHome, ok := os.LookupEnv("XDG_CONFIG_HOME")
	if !ok || configHome == "" {
		configHome = "$HOME/.config"
	}
	return filepath.Join(configHome, appname)
}

func getUserCacheHome(appname string) string {
	if ctx.isWindows {
		return filepath.Join("$HOME/Appdata/Local", appname, "Cache")
	}

	cacheHome, ok := os.LookupEnv("XDG_CACHE_HOME")
	if !ok || cacheHome == "" {
		cacheHome = "$HOME/.cache"
	}
	return filepath.Join(cacheHome, appname)
}

func getUserDataHome(appname string) string {
	if ctx.isWindows {
		return filepath.Join("$HOME/Appdata/Roaming", appname)
	}

	dataHome, ok := os.LookupEnv("XDG_DATA_HOME")
	if !ok || dataHome == "" {
		dataHome = "$HOME/.local/share"
	}
	return filepath.Join(dataHome, appname)
}

func getUserStateHome(appname string) string {
	if ctx.isWindows {
		return filepath.Join("$HOME/Appdata/Roaming", appname, "State")
	}

	stateHome, ok := os.LookupEnv("XDG_STATE_HOME")
	if !ok || stateHome == "" {
		stateHome = "$HOME/.local/state"
	}
	return filepath.Join(stateHome, appname)
}

func getUserRuntimeDir() (string, error) {
	id, err := uuid.NewV4()
	if err != nil {
		return "", err
	}
	if ctx.isWindows {
		return filepath.Join("C:/tmp", id.String()), nil
	}

	runtimeDir, ok := os.LookupEnv("XDG_RUNTIME_DIR")
	if !ok || runtimeDir == "" {
		runtimeDir = filepath.Join("/run/user", id.String())
	}
	return runtimeDir, nil
}

func expandHome(path string) string {
	cutPath, ok := strings.CutPrefix(path, "~")
	if ok {
		return ctx.homeDir + cutPath
	}
	cutPath, ok = strings.CutPrefix(path, "$HOME")
	if ok {
		return ctx.homeDir + cutPath
	}
	return path
}
