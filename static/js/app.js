const CURRENT_USER_NAME = document.body.dataset.userName || "";

// Sinkronkan label tombol tema saat halaman dimuat
function syncThemeLabel() {
    const isDark = document.documentElement.getAttribute('data-theme') === 'dark';
    const label = document.getElementById('themeLabel');
    if (label) {
        label.textContent = isDark ? 'Mode Terang' : 'Mode Gelap';
    }
}
syncThemeLabel();

// Pengalih Mode Gelap / Terang
function toggleTheme() {
    const isDark = document.documentElement.getAttribute('data-theme') === 'dark';
    if (isDark) {
        document.documentElement.removeAttribute('data-theme');
        localStorage.setItem('ruangpulih_theme', 'light');
    } else {
        document.documentElement.setAttribute('data-theme', 'dark');
        localStorage.setItem('ruangpulih_theme', 'dark');
    }
    syncThemeLabel();
}

// Format Rupiah
document.querySelectorAll('.tarif-text').forEach(el => {
    const nilai = parseInt(el.dataset.tarif, 10);
    if (!isNaN(nilai)) el.textContent = 'Rp ' + nilai.toLocaleString('id-ID');
});

// Navigasi Tab Sidebar Kiri
function switchTab(tabName) {
    document.querySelectorAll('.nav-item').forEach(btn => {
        btn.classList.toggle('active', btn.dataset.tab === tabName);
    });
    document.querySelectorAll('.feature-panel').forEach(panel => {
        panel.classList.toggle('active', panel.id === 'panel-' + tabName);
    });
    const url = new URL(window.location);
    url.searchParams.set('tab', tabName);
    window.history.replaceState({}, '', url);
    document.getElementById('sidebar').classList.remove('open');
}

function toggleSidebar() {
    if (window.innerWidth <= 960) {
        document.getElementById('sidebar').classList.toggle('open');
        return;
    }
    const collapsed = document.body.classList.toggle('sidebar-collapsed');
    localStorage.setItem('ruangpulih_sidebar_collapsed', collapsed ? '1' : '0');
}

// Pintasan dari Fitur 1 ke Fitur 3
function pilihDokterUntukOnline(dokterId) {
    switchTab('online');
    selectDoctorCard(dokterId);
}

// Pilih Kartu Dokter pada Fitur 3
function selectDoctorCard(dokterId) {
    const select = document.getElementById('onlinePsikiaterId');
    if (!select) return;
    select.value = dokterId;
    onDoctorSelectChange();
    select.focus();
}

function onDoctorSelectChange() {
    const select = document.getElementById('onlinePsikiaterId');
    const selectedOption = select.options[select.selectedIndex];
    document.querySelectorAll('.doctor-card').forEach(c => c.classList.remove('selected'));

    const infoBox = document.getElementById('doctorInfoBox');
    if (!select.value) {
        infoBox.style.display = 'none';
        return;
    }

    const card = document.getElementById('doc-card-' + select.value);
    if (card) card.classList.add('selected');

    const tarif = parseInt(selectedOption.dataset.tarif || '0', 10);
    document.getElementById('infoDocNama').textContent = selectedOption.dataset.nama;
    document.getElementById('infoDocSpec').textContent = selectedOption.dataset.spesialisasi;
    document.getElementById('infoDocTarif').textContent = 'Rp ' + tarif.toLocaleString('id-ID');
    infoBox.style.display = 'block';
}

// Hubungi Dokter Secara Online (WhatsApp)
function hubungiDokterLangsung(namaDokter, noWa) {
    const nomor = (noWa && noWa.trim() !== '') ? noWa.trim() : '6281200000000';
    const pesan = `Halo ${namaDokter}, saya ${CURRENT_USER_NAME} dari aplikasi RuangPulih ingin berkonsultasi secara online.`;
    window.open(`https://wa.me/${nomor}?text=${encodeURIComponent(pesan)}`, '_blank');
}

function hubungiDariForm() {
    const select = document.getElementById('onlinePsikiaterId');
    if (!select.value) {
        alert('Silakan pilih dokter psikiater terlebih dahulu.');
        return;
    }
    const opt = select.options[select.selectedIndex];
    const keluhan = document.getElementById('onlineKeluhan').value.trim();
    const tanggal = document.getElementById('onlineTanggal').value;
    const nomor = (opt.dataset.wa && opt.dataset.wa.trim() !== '') ? opt.dataset.wa.trim() : '6281200000000';

    let pesan = `Halo ${opt.dataset.nama}, saya ${CURRENT_USER_NAME} ingin mengajukan konsultasi online melalui RuangPulih.`;
    if (tanggal) pesan += `\nRencana Tanggal: ${tanggal}`;
    if (keluhan) pesan += `\nKeluhan: ${keluhan}`;

    window.open(`https://wa.me/${nomor}?text=${encodeURIComponent(pesan)}`, '_blank');
}

// Submit Buat Jadwal Konsultasi Online (Fitur 3 -> simpan ke Fitur 2)
const formKonsultasiOnline = document.getElementById('formKonsultasiOnline');
if (formKonsultasiOnline) {
    formKonsultasiOnline.addEventListener('submit', async function (e) {
        e.preventDefault();
        const payload = {
            psikiater_id: parseInt(document.getElementById('onlinePsikiaterId').value, 10),
            metode: document.getElementById('onlineMetode').value,
            tanggal: document.getElementById('onlineTanggal').value,
            jam: document.getElementById('onlineJam').value,
            keluhan: document.getElementById('onlineKeluhan').value
        };

        const res = await fetch('/konsultasi', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        if (res.ok) {
            window.location.href = '/?tab=jadwal';
        } else {
            alert('Gagal membuat jadwal konsultasi online.');
        }
    });
}

// CRUD Psikiater (Admin)
const formTambah = document.getElementById('formTambah');
if (formTambah) {
    formTambah.addEventListener('submit', async function (e) {
        e.preventDefault();
        const payload = {
            nama: document.getElementById('nama').value,
            poliklinik_id: parseInt(document.getElementById('poliklinik_id').value, 10),
            spesialisasi: document.getElementById('spesialisasi').value,
            tarif: parseInt(document.getElementById('tarif').value, 10),
            no_whatsapp: document.getElementById('no_whatsapp').value
        };
        const res = await fetch('/psikiater', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        if (res.ok) window.location.href = '/?tab=dokter';
        else alert('Gagal menambahkan data psikiater.');
    });
}

document.querySelectorAll('.btn-edit[data-id]').forEach(btn => {
    btn.addEventListener('click', async function () {
        const id = this.dataset.id;
        const res = await fetch('/psikiater/' + id);
        if (!res.ok) return alert('Data psikiater tidak ditemukan.');

        const hasil = await res.json();
        document.getElementById('editId').value = hasil.data.id;
        document.getElementById('editNama').value = hasil.data.nama;
        if (hasil.data.poliklinik_id) {
            document.getElementById('editPoliklinikId').value = hasil.data.poliklinik_id;
        }
        document.getElementById('editSpesialisasi').value = hasil.data.spesialisasi;
        document.getElementById('editTarif').value = hasil.data.tarif;
        document.getElementById('editNoWa').value = hasil.data.no_whatsapp || '';
        document.getElementById('modalEdit').classList.add('active');
    });
});

function tutupModal() {
    document.getElementById('modalEdit').classList.remove('active');
}

const formEdit = document.getElementById('formEdit');
if (formEdit) {
    formEdit.addEventListener('submit', async function (e) {
        e.preventDefault();
        const id = document.getElementById('editId').value;
        const payload = {
            nama: document.getElementById('editNama').value,
            poliklinik_id: parseInt(document.getElementById('editPoliklinikId').value, 10),
            spesialisasi: document.getElementById('editSpesialisasi').value,
            tarif: parseInt(document.getElementById('editTarif').value, 10),
            no_whatsapp: document.getElementById('editNoWa').value
        };
        const res = await fetch('/psikiater/' + id, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        if (res.ok) window.location.href = '/?tab=dokter';
        else alert('Gagal memperbarui data psikiater.');
    });
}

async function hapusPsikiater(id) {
    if (!confirm('Yakin ingin menghapus data psikiater ini?')) return;
    const res = await fetch('/psikiater/' + id, { method: 'DELETE' });
    if (res.ok) window.location.href = '/?tab=dokter';
    else alert('Gagal menghapus data.');
}

async function ubahStatusKonsultasi(id, status) {
    const res = await fetch('/konsultasi/' + id + '/status', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ status: status })
    });
    if (res.ok) window.location.href = '/?tab=jadwal';
    else alert('Gagal mengubah status konsultasi.');
}

// Sinkronkan filter aktif ke tombol Export CSV Psikiater (Admin)
const btnExportPsikiater = document.getElementById('btnExportPsikiater');
const formFilterPsikiater = document.getElementById('formFilterPsikiater');
if (btnExportPsikiater && formFilterPsikiater) {
    btnExportPsikiater.addEventListener('click', function () {
        const params = new URLSearchParams(new FormData(formFilterPsikiater));
        params.delete('tab');
        this.href = '/psikiater/export/csv?' + params.toString();
    });
}

// Fitur 4: Kirim Laporan / Konsultasi ke Admin (Pasien)
const formLaporanAdmin = document.getElementById('formLaporanAdmin');
if (formLaporanAdmin) {
    formLaporanAdmin.addEventListener('submit', async function (e) {
        e.preventDefault();
        const payload = {
            kategori: document.getElementById('laporanKategori').value,
            subjek: document.getElementById('laporanSubjek').value,
            pesan: document.getElementById('laporanPesan').value
        };

        const res = await fetch('/laporan', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        if (res.ok) {
            window.location.href = '/?tab=bantuan';
        } else {
            alert('Gagal mengirim laporan ke admin.');
        }
    });
}

function hubungiAdminWA() {
    const subjek = document.getElementById('laporanSubjek')?.value.trim() || '';
    const pesanInput = document.getElementById('laporanPesan')?.value.trim() || '';
    let teks = `Halo Admin RuangPulih, saya ${CURRENT_USER_NAME} ingin berkonsultasi / melaporkan kendala aplikasi.`;
    if (subjek) teks += `\nSubjek: ${subjek}`;
    if (pesanInput) teks += `\nDetail: ${pesanInput}`;
    window.open(`https://wa.me/6281200000000?text=${encodeURIComponent(teks)}`, '_blank');
}

// Modal Balas Laporan (Admin)
function bukaModalBalas(btn) {
    document.getElementById('balasLaporanId').value = btn.dataset.id;
    document.getElementById('balasSubjekText').textContent = btn.dataset.subjek;
    document.getElementById('balasPesanText').textContent = btn.dataset.pesan;
    document.getElementById('balasIsiAdmin').value = btn.dataset.balasan || '';
    document.getElementById('balasStatus').value = btn.dataset.status === 'Menunggu Respon' ? 'Selesai' : btn.dataset.status;
    document.getElementById('modalBalasLaporan').classList.add('active');
}

function tutupModalBalas() {
    document.getElementById('modalBalasLaporan').classList.remove('active');
}

const formBalasLaporan = document.getElementById('formBalasLaporan');
if (formBalasLaporan) {
    formBalasLaporan.addEventListener('submit', async function (e) {
        e.preventDefault();
        const id = document.getElementById('balasLaporanId').value;
        const payload = {
            balasan_admin: document.getElementById('balasIsiAdmin').value,
            status: document.getElementById('balasStatus').value
        };

        const res = await fetch('/laporan/' + id + '/balas', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        if (res.ok) {
            window.location.href = '/?tab=bantuan';
        } else {
            alert('Gagal menyimpan balasan admin.');
        }
    });
}

async function hapusLaporan(id) {
    if (!confirm('Yakin ingin menghapus tiket laporan ini?')) return;
    const res = await fetch('/laporan/' + id, { method: 'DELETE' });
    if (res.ok) window.location.href = '/?tab=bantuan';
    else alert('Gagal menghapus laporan.');
}