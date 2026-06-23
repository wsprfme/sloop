package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handleListProcesses(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	procs, err := s.Process.ListProcesses(client)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "list failed")
		return
	}
	jsonOK(w, procs)
}

func (s *Server) handleKillProcess(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	pidStr := chi.URLParam(r, "pid")
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid pid")
		return
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	if err := s.Process.KillProcess(client, pid); err != nil {
		jsonErr(w, http.StatusBadGateway, "kill failed")
		return
	}
	s.Store.AddAuditLog("process_kill", "server="+id+" pid="+pidStr)
	jsonOK(w, map[string]string{"status": "killed"})
}

func (s *Server) handleListServices(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	services, err := s.Process.ListServices(client)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "list failed")
		return
	}
	jsonOK(w, services)
}

func (s *Server) handleServiceAction(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	name := chi.URLParam(r, "name")
	action := chi.URLParam(r, "action")
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	if err := s.Process.ServiceAction(client, name, action); err != nil {
		jsonErr(w, http.StatusBadGateway, "action failed")
		return
	}
	s.Store.AddAuditLog("service_"+action, name)
	jsonOK(w, map[string]string{"status": "ok"})
}

func (s *Server) handleGetFirewall(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	fw, err := s.Process.GetFirewall(client)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "firewall failed")
		return
	}
	jsonOK(w, fw)
}

func (s *Server) handleAddFirewallRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Port   int    `json:"port"`
		Proto  string `json:"proto"`
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	if err := s.Process.AddFirewallRule(client, body.Port, body.Proto, body.Action); err != nil {
		jsonErr(w, http.StatusBadGateway, "add rule failed")
		return
	}
	s.Store.AddAuditLog("firewall_add", strconv.Itoa(body.Port)+"/"+body.Proto)
	jsonOK(w, map[string]string{"status": "added"})
}

func (s *Server) handleDeleteFirewallRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	numStr := chi.URLParam(r, "num")
	num, err := strconv.Atoi(numStr)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid rule number")
		return
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	if err := s.Process.DeleteFirewallRule(client, num); err != nil {
		jsonErr(w, http.StatusBadGateway, "delete rule failed")
		return
	}
	s.Store.AddAuditLog("firewall_delete", "rule="+numStr)
	jsonOK(w, map[string]string{"status": "deleted"})
}

func (s *Server) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := s.Store.ListAuditLogs(50)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "list failed")
		return
	}
	jsonOK(w, logs)
}