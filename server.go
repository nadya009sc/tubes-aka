package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	ukuranMaks = 2000000
	titikMaks  = 30
)

//go:embed index.html
var halaman []byte

var slotBenchmark = make(chan struct{}, 1)

type infoResp struct {
	Rows  int     `json:"rows"`
	MinPH float64 `json:"minPh"`
	MaxPH float64 `json:"maxPh"`
}

type cariReq struct {
	Algo string  `json:"algo"`
	Lo   float64 `json:"lo"`
	Hi   float64 `json:"hi"`
}

type sampel struct {
	Index int     `json:"index"`
	PH    float64 `json:"ph"`
}

type hasilAlgo struct {
	Nama   string   `json:"name"`
	Dari   int      `json:"from"`
	Sampai int      `json:"to"`
	Jumlah int      `json:"count"`
	Ns     float64  `json:"ns"`
	Contoh []sampel `json:"samples"`
}

type cariResp struct {
	Hasil  []hasilAlgo `json:"results"`
	Linear int         `json:"linearCount"`
}

type benchReq struct {
	Sizes  []int `json:"sizes"`
	Iter   bool  `json:"iter"`
	Rec    bool  `json:"rec"`
	Linear bool  `json:"linear"`
}

type benchBaris struct {
	N      int      `json:"n"`
	Iter   *float64 `json:"iter"`
	Rec    *float64 `json:"rec"`
	Linear *float64 `json:"linear"`
}

func kirimJSON(w http.ResponseWriter, kode int, isi interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(kode)
	json.NewEncoder(w).Encode(isi)
}

func kirimError(w http.ResponseWriter, kode int, pesan string) {
	kirimJSON(w, kode, map[string]string{"error": pesan})
}

func ptr(v float64) *float64 {
	if v < 0 {
		return nil
	}
	return &v
}

func handlerInfo(sorted []float64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kirimJSON(w, 200, infoResp{len(sorted), sorted[0], sorted[len(sorted)-1]})
	}
}

func handlerCari(sorted []float64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			kirimError(w, 405, "gunakan POST")
			return
		}
		var req cariReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			kirimError(w, 400, "JSON tidak valid")
			return
		}
		if req.Lo < 0 || req.Hi > 14 || req.Lo > req.Hi {
			kirimError(w, 400, "rentang pH harus 0-14 dan pH min <= pH maks")
			return
		}

		jalankan := func(nama string, f func([]float64, float64, float64) (int, int)) hasilAlgo {
			const ulang = 20000
			var kiri, kanan int
			mulai := time.Now()
			for i := 0; i < ulang; i++ {
				kiri, kanan = f(sorted, req.Lo, req.Hi)
			}
			h := hasilAlgo{Nama: nama, Dari: kiri, Sampai: kanan, Jumlah: kanan - kiri,
				Ns: float64(time.Since(mulai).Nanoseconds()) / ulang, Contoh: []sampel{}}
			for i := kiri; i < kanan && i < kiri+5; i++ {
				h.Contoh = append(h.Contoh, sampel{i, sorted[i]})
			}
			return h
		}

		resp := cariResp{Hasil: []hasilAlgo{}, Linear: RangeLinear(sorted, req.Lo, req.Hi)}
		if req.Algo == "iter" || req.Algo == "both" {
			resp.Hasil = append(resp.Hasil, jalankan("Iteratif", RangeIter))
		}
		if req.Algo == "rec" || req.Algo == "both" {
			resp.Hasil = append(resp.Hasil, jalankan("Rekursif", RangeRec))
		}
		if len(resp.Hasil) == 0 {
			kirimError(w, 400, "algo harus 'iter', 'rec', atau 'both'")
			return
		}
		kirimJSON(w, 200, resp)
	}
}

func handlerBenchmark(data []float64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			kirimError(w, 405, "gunakan POST")
			return
		}
		var req benchReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			kirimError(w, 400, "JSON tidak valid")
			return
		}
		if len(req.Sizes) == 0 || len(req.Sizes) > titikMaks {
			kirimError(w, 400, fmt.Sprintf("jumlah ukuran harus 1-%d", titikMaks))
			return
		}
		for _, n := range req.Sizes {
			if n < 1 || n > ukuranMaks {
				kirimError(w, 400, fmt.Sprintf("tiap n harus 1-%d", ukuranMaks))
				return
			}
		}
		if !req.Iter && !req.Rec && !req.Linear {
			kirimError(w, 400, "pilih minimal satu algoritma")
			return
		}

		select {
		case slotBenchmark <- struct{}{}:
			defer func() { <-slotBenchmark }()
		default:
			kirimError(w, 429, "benchmark lain sedang berjalan, coba lagi sebentar")
			return
		}

		hasil := RunBenchmark(data, req.Sizes, req.Iter, req.Rec, req.Linear, 40*time.Millisecond, nil)
		baris := make([]benchBaris, len(hasil))
		for i, x := range hasil {
			baris[i] = benchBaris{x.N, ptr(x.Iter), ptr(x.Rec), ptr(x.Linear)}
		}
		kirimJSON(w, 200, map[string]interface{}{"rows": baris})
	}
}

func StartServer(data, sorted []float64, addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(halaman)
	})
	mux.HandleFunc("/api/info", handlerInfo(sorted))
	mux.HandleFunc("/api/cari", handlerCari(sorted))
	mux.HandleFunc("/api/benchmark", handlerBenchmark(data))
	fmt.Println("Server jalan di http://localhost" + addr)
	return http.ListenAndServe(addr, mux)
}
