package deps

import (
	"go/build"
	"os"
	"sort"
)

type deps struct {
	stds map[string]bool
	pkgs map[string]bool
}

func (d *deps) load(name, dir string) error {
	if name == "C" {
		return nil
	}

	pkg, err := build.Import(name, dir, 0)
	if err != nil {
		return err
	}

	if name != "." {
		if pkg.Goroot {
			d.stds[pkg.ImportPath] = true
		} else {
			d.pkgs[pkg.ImportPath] = true
		}
	}

	for _, imp := range pkg.Imports {
		if !d.stds[imp] && !d.pkgs[imp] {
			if err := d.load(imp, pkg.Dir); err != nil {
				return err
			}
		}
	}
	return nil
}

func Find(dir string) (stds []string, pkgs []string, err error) {
	if dir == "" {
		dir, err = os.Getwd()
		if err != nil {
			return
		}
	}

	d := deps{
		stds: map[string]bool{},
		pkgs: map[string]bool{},
	}
	err = d.load(".", dir)
	if err != nil {
		return
	}

	stds = []string{}
	for n := range d.stds {
		stds = append(stds, n)
	}
	sort.Strings(stds)

	pkgs = []string{}
	for n := range d.pkgs {
		pkgs = append(pkgs, n)
	}
	sort.Strings(pkgs)

	return
}
