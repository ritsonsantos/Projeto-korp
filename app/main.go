package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestsTotal = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "http_server_requests_total",
		Help: "Total de requisicoes recebidas pelo servidor.",
	},
)

var serviceUp = prometheus.NewGauge(
	prometheus.GaugeOpts{
		Name: "http_server_up",
		Help: "Disponibilidade do servico.",
	},
)

func projetoKorpHandler(w http.ResponseWriter, r *http.Request) {

	requestsTotal.Inc()

	w.Header().Set("Content-Type", "application/json")

	response := map[string]string{
		"nome":    "Projeto Korp",
		"horario": time.Now().UTC().Format(time.RFC3339),
	}

	json.NewEncoder(w).Encode(response)
}

func main() {

	prometheus.MustRegister(requestsTotal)
	prometheus.MustRegister(serviceUp)

	serviceUp.Set(1)

	http.HandleFunc("/projeto-korp", projetoKorpHandler)

	http.Handle("/metrics", promhttp.Handler())

	log.Println("Servidor iniciado na porta 8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		log.Fatal(err)
	}
}
