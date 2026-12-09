package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"text/tabwriter"
)

type Change struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Field string `json:"field"`
	Before string `json:"before,omitempty"`
	After string `json:"after,omitempty"`
}

type Comparison struct {
	Changes []Change `json:"changes"`
	Compared []string `json:"compared"`
	Skipped []string `json:"skipped"`
}

func containsGroup(r Report, group string) bool {
	for _, g := range r.Coverage {
		if g == group { return true }
	}
	return false
}

func compareReports(before, after Report) Comparison {
	result := Comparison{Changes: []Change{}, Compared: []string{}, Skipped: []string{}}
	add := func(kind, name, field, old, new string) {
		if old != new {
			result.Changes = append(result.Changes, Change{kind,name,field,old,new})
		}
	}
	for _, group := range []string{"core","plugins","themes"} {
		if !containsGroup(before,group) || !containsGroup(after,group) {
			result.Skipped = append(result.Skipped,group)
			continue
		}
		if group=="core" && (before.Core=="unknown" || after.Core=="unknown" || before.Core=="" || after.Core=="") {
			result.Skipped = append(result.Skipped,group)
			continue
		}
		result.Compared = append(result.Compared,group)
		if group=="core" {
			add("core","wordpress","version",before.Core,after.Core)
			continue
		}
		oldList,newList := before.Plugins,after.Plugins
		if group=="themes" { oldList,newList=before.Themes,after.Themes }
		oldMap,newMap := map[string]Component{},map[string]Component{}
		for _, c := range oldList { oldMap[c.Name]=c }
		for _, c := range newList { newMap[c.Name]=c }
		names := make([]string,0,len(oldMap)+len(newMap))
		for name := range oldMap { names=append(names,name) }
		for name := range newMap { if _,ok:=oldMap[name]; !ok {names=append(names,name)} }
		sort.Strings(names)
		for _, name := range names {
			a,aok:=oldMap[name]
			b,bok:=newMap[name]
			switch {
			case !aok: add(group,name,"added","",b.Version)
			case !bok: add(group,name,"removed",a.Version,"")
			default:
				add(group,name,"version",a.Version,b.Version)
				add(group,name,"status",a.Status,b.Status)
				add(group,name,"update",a.Update,b.Update)
				add(group,name,"update_version",a.UpdateVersion,b.UpdateVersion)
			}
		}
	}
	return result
}

func loadReport(path string) (Report,error) {
	var r Report
	f,err:=os.Open(path)
	if err!=nil {return r,err}
	defer f.Close()
	d:=json.NewDecoder(f)
	if err=d.Decode(&r);err!=nil {return r,err}
	var extra any
	if err=d.Decode(&extra);err!=io.EOF {return r,errors.New("unexpected trailing data")}
	if len(r.Coverage)==0 {return r,errors.New("report has no coverage metadata; regenerate the inventory")}
	seen:=map[string]bool{}
	for _,g:=range r.Coverage {
		if seen[g] || (g!="core" && g!="plugins" && g!="themes") {return r,errors.New("invalid coverage metadata")}
		seen[g]=true
	}
	for _,g:=range []struct{name string; list []Component}{{"plugins",r.Plugins},{"themes",r.Themes}} {
		if !seen[g.name] {continue}
		if g.list==nil {return r,fmt.Errorf("missing %s inventory",g.name)}
		names:=map[string]bool{}
		for _,c:=range g.list {
			if c.Name=="" || names[c.Name] || c.Version=="" {return r,fmt.Errorf("invalid %s component",g.name)}
			names[c.Name]=true
		}
	}
	return r,nil
}

func runDiff(args []string,out,errOut io.Writer) error {
	fs:=flag.NewFlagSet("wpmapper diff",flag.ContinueOnError)
	fs.SetOutput(errOut)
	before:=fs.String("before","","earlier inventory JSON")
	after:=fs.String("after","","later inventory JSON")
	format:=fs.String("format","table","table or json")
	if err:=fs.Parse(args);err!=nil {return err}
	if fs.NArg()!=0 || *before=="" || *after=="" {return errors.New("provide -before and -after")}
	if *format!="table" && *format!="json" {return errors.New("format must be table or json")}
	a,err:=loadReport(*before);if err!=nil {return fmt.Errorf("before: %w",err)}
	b,err:=loadReport(*after);if err!=nil {return fmt.Errorf("after: %w",err)}
	result:=compareReports(a,b)
	if *format=="json" {
		e:=json.NewEncoder(out);e.SetIndent("","  ");return e.Encode(result)
	}
	t:=tabwriter.NewWriter(out,0,4,2,' ',0)
	fmt.Fprintf(t,"Compared: %v\nSkipped (missing coverage): %v\n",result.Compared,result.Skipped)
	fmt.Fprintln(t,"TYPE\tNAME\tFIELD\tBEFORE\tAFTER")
	for _,c:=range result.Changes {fmt.Fprintf(t,"%s\t%s\t%s\t%s\t%s\n",c.Kind,safe(c.Name),c.Field,safe(c.Before),safe(c.After))}
	fmt.Fprintf(t,"\n%d observed inventory changes; not vulnerability findings.\n",len(result.Changes))
	return t.Flush()
}
