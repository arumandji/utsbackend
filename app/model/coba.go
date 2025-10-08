package models


type AlumniIndustri struct {
	ID         int       `json:"id"`
	Nama       string    `json:"nama"`
	Jurusan    string    `json:"jurusan"`
	Angkatan   int       `json:"angkatan"`
	TahunLulus int       `json:"tahun_lulus"`
	BidangIndustri string `json:"bidang_industri"`
	TanggalMulaiKerja string `json:"tanggal_mulai_kerja"`
}