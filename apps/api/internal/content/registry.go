package content

// Field option helpers keep the descriptors below compact.
type opt func(*Field)

func tr(f *Field)         { f.Translatable = true }
func req(f *Field)        { f.Required = true }
func filterable(f *Field) { f.Filterable = true }
func searchable(f *Field) { f.Searchable = true }
func detailOnly(f *Field) { f.DetailOnly = true }
func private(f *Field)    { f.Private = true }
func limit(n int) opt     { return func(f *Field) { f.MaxLen = n } }
func def(v any) opt       { return func(f *Field) { f.Default = v } }
func options(o ...string) opt {
	return func(f *Field) { f.Options = o }
}

func fld(name, label string, kind Kind, opts ...opt) Field {
	f := Field{Name: name, Label: label, Kind: kind}
	for _, o := range opts {
		o(&f)
	}
	return f
}

func ref(name, label, target string, opts ...opt) Field {
	f := fld(name, label, KindRef, opts...)
	f.Ref = target
	return f
}

func refs(name, label, target, joinTable, joinFK, joinRefFK string) Field {
	return Field{Name: name, Label: label, Kind: KindRefs, Ref: target,
		JoinTable: joinTable, JoinFK: joinFK, JoinRefFK: joinRefFK}
}

var (
	sortOrder = fld("sort_order", "Urutan", KindInt, req, def(0))
	isActive  = fld("is_active", "Aktif", KindBool, req, def(true), filterable)
	contactP  = fld("contact_person", "Narahubung", KindText)
	contactTl = fld("contact_phone", "Telepon Narahubung", KindText, limit(50))
	statusF   = fld("status", "Status", KindEnum, req, def("draft"), options("draft", "published", "archived"))
	pubAt     = fld("published_at", "Tanggal Terbit", KindDatetime)
)

// registryList is the ordered list of all resources (schema order).
var registryList = []Resource{
	{
		Name: "journals", Table: "journals", Label: "Jurnal",
		HasSlug: true, SlugFrom: "title", Visibility: VisActiveFlag, DefaultOrder: "sort_order ASC, id DESC",
		Fields: []Field{
			fld("title", "Judul", KindText, tr, req, searchable),
			fld("institution_name", "Institusi", KindText, searchable),
			fld("journal_type", "Jenis Jurnal", KindText, filterable, limit(100)),
			fld("accreditation_level", "Akreditasi", KindText, filterable, limit(100)),
			fld("publication_period", "Periode Terbit", KindText, limit(100)),
			fld("journal_url", "URL Jurnal", KindURL),
			fld("indexing_platforms", "Platform Indeksasi", KindList),
			fld("cover_image", "Sampul", KindFile),
			fld("collaboration_letter_path", "Surat Kerja Sama", KindFile),
			fld("collaboration_certificate_path", "Sertifikat Kerja Sama", KindFile),
			fld("description", "Deskripsi", KindTextarea, tr, searchable),
			contactP, contactTl, sortOrder, isActive,
		},
	},
	{
		Name: "researches", Table: "researches", Label: "Riset",
		HasSlug: true, SlugFrom: "title", Visibility: VisActiveFlag, DefaultOrder: "sort_order ASC, id DESC",
		Fields: []Field{
			fld("title", "Judul", KindText, tr, req, searchable),
			fld("institution_name", "Institusi", KindText, searchable),
			fld("research_category", "Kategori Riset", KindText, filterable, limit(100)),
			fld("status", "Status", KindText, filterable, limit(50)),
			fld("year_label", "Tahun", KindText, filterable, limit(50)),
			fld("location", "Lokasi", KindText),
			fld("research_url", "URL Riset", KindURL),
			fld("keywords", "Kata Kunci", KindList),
			fld("cover_image", "Sampul", KindFile),
			fld("proposal_document_path", "Dokumen Proposal", KindFile),
			fld("report_document_path", "Dokumen Laporan", KindFile),
			fld("description", "Deskripsi", KindTextarea, tr, searchable),
			fld("lead_researcher", "Peneliti Utama", KindText, searchable),
			contactP, contactTl, sortOrder, isActive,
		},
	},
	{
		Name: "activities", Table: "activities", Label: "Kegiatan",
		HasSlug: true, SlugFrom: "title", Visibility: VisActiveFlag, DefaultOrder: "sort_order ASC, event_date DESC, id DESC",
		Fields: []Field{
			fld("title", "Judul", KindText, tr, req, searchable),
			fld("organizer_name", "Penyelenggara", KindText, searchable),
			fld("activity_type", "Jenis Kegiatan", KindText, filterable, limit(100)),
			fld("status", "Status", KindText, filterable, limit(50)),
			fld("schedule_label", "Label Jadwal", KindText, tr),
			fld("event_date", "Tanggal Kegiatan", KindDate),
			fld("location", "Lokasi", KindText),
			fld("activity_url", "URL Kegiatan", KindURL),
			fld("tags", "Tag", KindList),
			fld("cover_image", "Sampul", KindFile),
			fld("document_path", "Dokumen", KindFile),
			fld("gallery_link", "Tautan Galeri", KindURL),
			fld("description", "Deskripsi", KindTextarea, tr, searchable),
			contactP, contactTl, sortOrder, isActive,
		},
	},
	{
		Name: "collaborations", Table: "collaborations", Label: "Kolaborasi",
		HasSlug: true, SlugFrom: "title", Visibility: VisActiveFlag, DefaultOrder: "sort_order ASC, id DESC",
		Fields: []Field{
			fld("title", "Judul", KindText, tr, req, searchable),
			fld("partner_name", "Mitra", KindText, searchable),
			fld("collaboration_type", "Jenis Kolaborasi", KindText, filterable, limit(100)),
			fld("status", "Status", KindText, filterable, limit(50)),
			fld("period_label", "Periode", KindText, tr),
			fld("location", "Lokasi", KindText),
			fld("collaboration_url", "URL Kolaborasi", KindURL),
			fld("focus_areas", "Bidang Fokus", KindList),
			fld("cover_image", "Sampul", KindFile),
			fld("mou_document_path", "Dokumen MoU", KindFile),
			fld("loa_document_path", "Dokumen LoA", KindFile),
			fld("description", "Deskripsi", KindTextarea, tr, searchable),
			contactP, contactTl, sortOrder, isActive,
		},
	},
	{
		Name: "members", Table: "members", Label: "Anggota",
		HasSlug: true, SlugFrom: "name", Visibility: VisActiveFlag, DefaultOrder: "sort_order ASC, name ASC, id ASC",
		Fields: []Field{
			fld("name", "Nama", KindText, req, searchable),
			fld("role_title", "Jabatan", KindText, tr),
			fld("institution_name", "Institusi", KindText, searchable),
			fld("membership_type", "Jenis Keanggotaan", KindText, filterable, limit(100)),
			fld("expertise_area", "Bidang Keahlian", KindText, tr, searchable),
			fld("region", "Wilayah", KindText, filterable),
			fld("profile_url", "URL Profil", KindURL),
			fld("avatar_image", "Foto", KindFile),
			fld("cv_document_path", "Dokumen CV", KindFile),
			fld("bio", "Biografi", KindTextarea, tr),
			fld("contact_email", "Email", KindEmail, detailOnly),
			fld("contact_phone", "Telepon Narahubung", KindText, limit(50), private), sortOrder, isActive,
		},
	},
	{
		Name: "faqs", Table: "faqs", Label: "FAQ",
		Visibility: VisActiveFlag, DefaultOrder: "sort_order ASC, id ASC",
		Fields: []Field{
			fld("question", "Pertanyaan", KindText, tr, req, searchable, limit(512)),
			fld("answer", "Jawaban", KindTextarea, tr, req, searchable),
			sortOrder, isActive,
		},
	},
	{
		Name: "pages", Table: "pages", Label: "Halaman",
		HasSlug: true, SlugFrom: "title", Visibility: VisPublished, DefaultOrder: "id DESC",
		Fields: []Field{
			fld("title", "Judul", KindText, tr, req, searchable),
			fld("excerpt", "Ringkasan", KindTextarea, tr),
			fld("body_html", "Isi", KindHTML, tr),
			fld("meta_title", "Meta Title", KindText, tr),
			fld("meta_description", "Meta Description", KindTextarea, tr, limit(512)),
			fld("og_image", "Gambar OG", KindFile),
			statusF, pubAt,
		},
	},
	{
		Name: "posts", Table: "posts", Label: "Berita",
		HasSlug: true, SlugFrom: "title", Visibility: VisPublished, DefaultOrder: "published_at DESC, id DESC",
		SlugFilters: []SlugFilter{
			{Param: "category", RefTable: "categories", Column: "category_id"},
			{Param: "author", RefTable: "authors", Column: "author_id"},
			{Param: "tag", RefTable: "tags", JoinTable: "post_tag", JoinFK: "post_id", JoinRefFK: "tag_id"},
		},
		FilterAliases: map[string]string{"featured": "is_featured"},
		RelatedBy:     "category_id", RelatedLimit: 3,
		Fields: []Field{
			fld("title", "Judul", KindText, tr, req, searchable),
			ref("author_id", "Penulis", "authors", req, filterable),
			ref("category_id", "Kategori", "categories", filterable),
			refs("tags", "Tag", "tags", "post_tag", "post_id", "tag_id"),
			fld("excerpt", "Ringkasan", KindTextarea, tr, searchable),
			fld("content_html", "Isi", KindHTML, tr),
			fld("featured_image", "Gambar Utama", KindFile),
			fld("is_featured", "Unggulan", KindBool, req, def(false), filterable),
			fld("meta_title", "Meta Title", KindText, tr),
			fld("meta_description", "Meta Description", KindTextarea, tr, limit(512)),
			fld("canonical_url", "Canonical URL", KindURL),
			fld("reading_time", "Waktu Baca (menit)", KindInt, req, def(0)),
			statusF, pubAt,
		},
	},
	{
		Name: "categories", Table: "categories", Label: "Kategori",
		HasSlug: true, SlugFrom: "name", Visibility: VisActiveFlag, DefaultOrder: "sort_order ASC, name ASC, id ASC",
		Fields: []Field{
			fld("name", "Nama", KindText, tr, req, searchable),
			fld("description", "Deskripsi", KindTextarea, tr),
			ref("parent_id", "Induk", "categories", filterable),
			sortOrder, isActive,
		},
	},
	{
		Name: "tags", Table: "tags", Label: "Tag",
		HasSlug: true, SlugFrom: "name", Visibility: VisAlways, DefaultOrder: "name ASC, id ASC",
		Fields: []Field{
			fld("name", "Nama", KindText, tr, req, searchable),
		},
	},
	{
		Name: "authors", Table: "authors", Label: "Penulis",
		HasSlug: true, SlugFrom: "name", Visibility: VisActiveFlag, DefaultOrder: "name ASC, id ASC",
		Fields: []Field{
			fld("name", "Nama", KindText, req, searchable),
			fld("bio", "Biografi", KindTextarea, tr),
			fld("avatar_image", "Foto", KindFile),
			isActive,
		},
	},
	{
		Name: "menu_items", Table: "menu_items", Label: "Menu",
		Visibility: VisAlways, AdminOnly: true, DefaultOrder: "location ASC, sort_order ASC, id ASC",
		Fields: []Field{
			fld("location", "Lokasi", KindEnum, req, filterable, options("header", "footer")),
			ref("parent_id", "Induk", "menu_items", filterable),
			fld("label", "Label", KindText, tr, req, searchable),
			fld("url", "URL", KindText, req, limit(512)),
			sortOrder,
			fld("open_new_tab", "Buka di Tab Baru", KindBool, req, def(false)),
		},
	},
	{
		Name: "redirects", Table: "redirects", Label: "Redirect",
		Visibility: VisActiveFlag, AdminOnly: true, DefaultOrder: "from_path ASC",
		Fields: []Field{
			fld("from_path", "Dari Path", KindText, req, searchable, limit(191)),
			fld("to_path", "Ke Path", KindText, req, searchable, limit(512)),
			fld("status_code", "Kode Status", KindInt, req, def(301)),
			isActive,
		},
	},
}

var registryMap = func() map[string]Resource {
	m := make(map[string]Resource, len(registryList))
	for _, r := range registryList {
		m[r.Name] = r
	}
	return m
}()

// Registry returns every resource by name. Treat the result as read-only.
func Registry() map[string]Resource { return registryMap }

// Resources returns every resource in schema order. Treat as read-only.
func Resources() []Resource { return registryList }

// Lookup returns the resource with the given name.
func Lookup(name string) (Resource, bool) {
	r, ok := registryMap[name]
	return r, ok
}
