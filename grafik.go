package main 

import (
	"fmt"
	"math"
	"os"
	"strings"
)

type garis struct {
	nama string
	warna string 
	nilai func(Result) float64
}

func semuaGaris() []garis {
	return []garis{
		{"Iteratif", "#2563eb", func(r Result) float64 { return r.Iter }},
		{"Rekursif", "#dc2626", func(r Result) float64 { return r.Rec }},
		{"Linear", "#16a34a", func(r Result) float64 { return r.Linear }},
	}
}

func CetakGrafikASCII(res []Result){
	const lebar = 50 
	minV, maxV := math.Inf(1), 0.0
	for _, r := range res {
		for _, g := range semuaGaris() {
			if v := g.nilai(r); v > 0 {
				minV = math.Min(minV, v)
				maxV = math.Max(maxV, v)
			}
		}
	}
	if maxV == 0 {
		return
	}
	bawah, atas := math.Log10(minV)-0.1, math.Log10(maxV)
	tanda := []string{"#", "=", "-"}

	fmt.Println("\nGrafik running time (skala logaritmik, makin panjang = makin lambat):")
	for _, r := range res {
		fmt.Printf("n=%d\n", r.N)
		for i, g := range semuaGaris() {
			v := g.nilai(r)
			if v <= 0 {
				continue
			}
			panjang := int((math.Log10(v) - bawah) / (atas - bawah) * lebar)
			if panjang < 1 {
				panjang = 1
			}
			fmt.Printf("  %-9s %s %s\n", g.nama, strings.Repeat(tanda[i], panjang), fmtNs(v))
		}
	}
}

func buatSVG(res []Result, judul string, logY, denganLinear bool) string {
	const W, H, kiri, kanan, atas, bawah = 760.0, 420.0, 80.0, 20.0, 40.0, 60.0
	lebar, tinggi := W-kiri-kanan, H-atas-bawah

	var gs []garis
	for _, g := range semuaGaris() {
		if g.nama == "Linear" && !denganLinear {
			continue
		}
		gs = append(gs, g)
	}

	minY, maxY := math.Inf(1), 0.0
	for _, r := range res {
		for _, g := range gs {
			if v := g.nilai(r); v > 0 {
				minY, maxY = math.Min(minY, v), math.Max(maxY, v)
			}
		}
	}
	if maxY == 0 {
		return ""
	}
	maxN := float64(res[len(res)-1].N)
	eMin, eMax := math.Floor(math.Log10(minY)), math.Ceil(math.Log10(maxY))

	posY := func(v float64) float64 {
		if logY {
			return atas + tinggi - (math.Log10(v)-eMin)/(eMax-eMin)*tinggi
		}
		return atas + tinggi - v/(maxY*1.1)*tinggi
	}
	posX := func(n float64) float64 { return kiri + n/maxN*lebar }

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" font-family="sans-serif" font-size="12">`, W, H)
	fmt.Fprintf(&b, `<rect width="%.0f" height="%.0f" fill="white"/>`, W, H)
	fmt.Fprintf(&b, `<text x="%.0f" y="22" text-anchor="middle" font-size="15" font-weight="bold">%s</text>`, W/2, judul)

	// garis bantu dan label sumbu Y
	garisY := func(v float64) {
		y := posY(v)
		fmt.Fprintf(&b, `<line x1="%.0f" y1="%.1f" x2="%.0f" y2="%.1f" stroke="#ddd"/>`, kiri, y, W-kanan, y)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.1f" text-anchor="end">%s</text>`, kiri-6, y+4, fmtNs(v))
	}
	if logY {
		for e := eMin; e <= eMax; e++ {
			garisY(math.Pow(10, e))
		}
	} else {
		for i := 0; i <= 5; i++ {
			garisY(maxY * 1.1 * float64(i) / 5)
		}
	}

	// label sumbu X
	for i := 0; i <= 5; i++ {
		n := maxN * float64(i) / 5
		fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" text-anchor="middle">%d</text>`, posX(n), atas+tinggi+18, int(n))
	}
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle">Ukuran input (n)</text>`, kiri+lebar/2, H-26)
	fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="none" stroke="#333"/>`, kiri, atas, lebar, tinggi)

	// garis data
	for _, g := range gs {
		var titik []string
		for _, r := range res {
			if v := g.nilai(r); v > 0 {
				titik = append(titik, fmt.Sprintf("%.1f,%.1f", posX(float64(r.N)), posY(v)))
			}
		}
		if len(titik) == 0 {
			continue
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="2"/>`, strings.Join(titik, " "), g.warna)
		for _, t := range titik {
			xy := strings.Split(t, ",")
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="3" fill="%s"/>`, xy[0], xy[1], g.warna)
		}
	}

	// legenda
	lx := kiri + 10
	for _, g := range gs {
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="12" height="12" fill="%s"/>`, lx, atas+8, g.warna)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f">%s</text>`, lx+16, atas+18, g.nama)
		lx += 110
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func EksporHTML(res []Result, fileHTML, fileCSV string) error {
	var h strings.Builder
	h.WriteString("<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>Hasil Benchmark Binary Search</title>")
	h.WriteString("<style>body{font-family:sans-serif;max-width:820px;margin:20px auto}")
	h.WriteString("table{border-collapse:collapse}td,th{border:1px solid #999;padding:4px 10px;text-align:right}</style></head><body>")
	h.WriteString("<h1>Running Time Binary Search: Iteratif vs Rekursif</h1>")
	h.WriteString("<h2>Grafik 1: Iteratif vs Rekursif vs Linear (skala log)</h2>")
	h.WriteString(buatSVG(res, "Iteratif vs Rekursif vs Linear", true, true))
	h.WriteString("<h2>Grafik 2: Iteratif vs Rekursif (skala linear)</h2>")
	h.WriteString(buatSVG(res, "Iteratif vs Rekursif", false, false))
	h.WriteString("<h2>Tabel</h2><table><tr><th>n</th><th>Iteratif</th><th>Rekursif</th><th>Linear</th></tr>")
	for _, r := range res {
		fmt.Fprintf(&h, "<tr><td>%d</td><td>%s</td><td>%s</td><td>%s</td></tr>", r.N, fmtNs(r.Iter), fmtNs(r.Rec), fmtNs(r.Linear))
	}
	h.WriteString("</table></body></html>")
	if err := os.WriteFile(fileHTML, []byte(h.String()), 0644); err != nil {
		return err
	}

	var c strings.Builder
	c.WriteString("n,iteratif_ns,rekursif_ns,linear_ns\n")
	for _, r := range res {
		fmt.Fprintf(&c, "%d,%.2f,%.2f,%.2f\n", r.N, r.Iter, r.Rec, r.Linear)
	}
	return os.WriteFile(fileCSV, []byte(c.String()), 0644)
}