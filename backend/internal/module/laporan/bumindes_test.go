package laporan

import "testing"

// Awal bulan berikutnya harus sama dengan akhir bulan sebelumnya, dan akhir = awal + perubahan bersih.
func TestRekonstruksiKonsisten(t *testing.T) {
	months := make([]rekapBulan, 12)
	net := make([]Warga, 12)
	for i := range months {
		months[i] = rekapBulan{Bulan: i + 1}
	}
	net[0].add(1, "L", 3) // WNI laki-laki +3 pada Januari
	net[1].add(2, "P", -1)
	net[11].add(1, "P", 2)

	var akhir Warga
	akhir.add(1, "L", 100)
	akhir.add(1, "P", 90)
	akhir.add(2, "P", 4)
	rekonstruksi(months, net, akhir)

	if months[11].Akhir != akhir {
		t.Fatalf("akhir Desember = %+v, want %+v", months[11].Akhir, akhir)
	}
	for m := 0; m < 12; m++ {
		want := Warga{
			WNI: SexCount{L: months[m].Awal.WNI.L + net[m].WNI.L, P: months[m].Awal.WNI.P + net[m].WNI.P},
			WNA: SexCount{L: months[m].Awal.WNA.L + net[m].WNA.L, P: months[m].Awal.WNA.P + net[m].WNA.P},
		}
		if months[m].Akhir != want {
			t.Errorf("bulan %d: akhir %+v != awal+net %+v", m+1, months[m].Akhir, want)
		}
		if m > 0 && months[m].Awal != months[m-1].Akhir {
			t.Errorf("bulan %d: awal %+v != akhir bulan lalu %+v", m+1, months[m].Awal, months[m-1].Akhir)
		}
	}
}

func TestWargaAddMemisahkanWNA(t *testing.T) {
	var w Warga
	w.add(1, "L", 1) // WNI
	w.add(3, "P", 1) // dua kewarganegaraan dihitung WNI
	w.add(2, "L", 1) // WNA
	if w.WNI.Total() != 2 || w.WNA.Total() != 1 {
		t.Fatalf("got %+v", w)
	}
}

func TestFilterPlaceholderGanda(t *testing.T) {
	var f filter
	f.add("a = ?", 1)
	f.add("(b ILIKE ? OR c LIKE ?)", "x")
	if got := f.where(); got != "a = $1 AND (b ILIKE $2 OR c LIKE $2)" {
		t.Fatalf("where = %q", got)
	}
	lim, args := f.limit(3, 50)
	if lim != " LIMIT $3 OFFSET $4" || len(args) != 4 || args[2] != 50 || args[3] != 100 {
		t.Fatalf("limit = %q %v", lim, args)
	}
}
