package main

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// generate writes the MCP server code of every file to generate that has
// services, in the languages of the parameter lang: Go (the default), Rust,
// C++, or all three.
//
// Services, methods, messages, fields, enums, comments and options come
// from kiln's graph (irv1); whether a field is required or only set by the
// server comes from kiln's facts; the features of every element are
// resolved from the request's descriptors (features.go).
//
// The graph and the facts are read a file at a time, with g.IRFile and
// g.FactsFile: the files to generate at once, and a file that is only
// imported when a type leads into it (model.go). g.IR() and g.Facts() would
// decode every dependency.
func generate(g *plugin.Gen) error {
	_, err := run(g)
	return err
}

// run is generate, and returns what it read of kiln's graph.
func run(g *plugin.Gen) (*api, error) {
	p, err := parseParams(g.Params())
	if err != nil {
		return nil, err
	}
	if err := checkVersions(g); err != nil {
		return nil, err
	}
	feats, err := resolveFeatures(g.Request)
	if err != nil {
		return nil, err
	}
	a, err := newAPI(g, feats, p)
	if err != nil {
		return nil, err
	}
	if err := a.checkToolSelection(p.langs); err != nil {
		return a, err
	}
	for _, lang := range p.langs {
		var err error
		switch lang {
		case langGo:
			err = a.generateGo(g)
		case langRust:
			err = a.generateRust(g)
		case langCpp:
			err = a.generateCpp(g)
		}
		if err != nil {
			return a, err
		}
		if a.err != nil {
			return a, a.err
		}
	}
	return a, a.err
}

// checkVersions fails when kiln sent the graph or the facts in a format
// this plugin does not read. It reads only the "version" member, which
// kiln writes first, so it does not scan the rest.
func checkVersions(g *plugin.Gen) error {
	c, err := g.Context()
	if err != nil {
		return err
	}
	if v, err := jsonVersion(c.GetIr()); err != nil || v != irv1.Version {
		return fmt.Errorf("kiln sent the graph as %q (%v); this plugin reads %s", v, err, irv1.Version)
	}
	if v, err := jsonVersion(c.GetFacts()); err != nil || v != factsv1.Version {
		return fmt.Errorf("kiln sent the facts as %q (%v); this plugin reads %s", v, err, factsv1.Version)
	}
	return nil
}

// jsonVersion returns the string member "version" of the JSON object data,
// skipping the members before it without decoding them.
func jsonVersion(data []byte) (string, error) {
	d := jsontext.NewDecoder(bytes.NewReader(data))
	if t, err := d.ReadToken(); err != nil || t.Kind() != '{' {
		return "", fmt.Errorf("not a JSON object")
	}
	for d.PeekKind() == '"' {
		name, err := d.ReadToken()
		if err != nil {
			return "", err
		}
		if name.String() != "version" {
			if err := d.SkipValue(); err != nil {
				return "", err
			}
			continue
		}
		v, err := d.ReadToken()
		if err != nil || v.Kind() != '"' {
			return "", fmt.Errorf("version is not a string")
		}
		return v.String(), nil
	}
	return "", fmt.Errorf("no version")
}
