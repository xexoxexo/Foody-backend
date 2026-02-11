# 🔥 Panduan Testing API dengan Thunder Client

## ⚠️ Langkah Penting (Harus Diikuti!)

### Step 1: Pastikan Server Running
Buka terminal di folder `backend` dan jalankan:
```bash
npm run server
```

**Output yang harus muncul:**
```
DB Connected
http://localhost:4000
```

### Step 2: Konfigurasi Thunder Client

1. **Buka Thunder Client** di VS Code
2. **Klik New Request**
3. **Set Method**: `POST`
4. **Set URL**: `http://localhost:4000/api/food/add`

### Step 3: Setup Body (Sangat Penting!)

**PENTING**: Jangan gunakan JSON! Gunakan **Form-Data**

1. Klik tab **Body**
2. Pilih **Form** (bukan Form Encode, bukan JSON!)
3. Tambahkan field berikut:

| Key         | Type | Value                              |
|-------------|------|------------------------------------|
| `image`     | File | [Pilih file gambar .jpg/.png]      |
| `name`      | Text | Nasi Goreng Spesial                |
| `description` | Text | Nasi goreng dengan bumbu istimewa |
| `price`     | Text | 25000                              |
| `category`  | Text | Main Course                        |

### Step 4: WAJIB! Nama Field Image Harus "image"

**ERROR UMUM**: Field file harus diberi nama **`image`** (lowercase)

❌ **SALAH**: `Image`, `img`, `file`, `picture`
✅ **BENAR**: `image`

### Step 5: Send Request

Klik tombol **Send**

**Response yang benar:**
```json
{
  "success": true,
  "message": "Food Added Successfully",
  "data": {
    "name": "Nasi Goreng Spesial",
    "description": "Nasi goreng dengan bumbu istimewa",
    "price": 25000,
    "category": "Main Course",
    "image": "1707654321000food_6.png",
    "_id": "..."
  }
}
```

## 🐛 Troubleshooting

### Error: "Image file is required"
**Penyebab**: Field file tidak diberi nama "image"
**Solusi**: Pastikan nama field file adalah `image` (lowercase)

### Error: "All fields are required"
**Penyebab**: Ada field yang kosong
**Solusi**: Pastikan semua field terisi (name, description, price, category, image)

### Error: "Connection refused"
**Penyebab**: Server belum running
**Solusi**: Jalankan `npm run server` di terminal

### Error: "Cannot find module"
**Penyebab**: Dependencies belum terinstall
**Solusi**: Jalankan `npm install`

## 📸 Screenshot Thunder Client (Referensi)

**Tab Body - Form:**
```
┌─────────────────────────────────────────┐
│ Body                                     │
├─────────────────────────────────────────┤
│ ○ None                                   │
│ ○ Json                                   │
│ ● Form         <-- PILIH INI!            │
│ ○ Form Encode                            │
│ ○ Xml                                    │
│ ○ Text                                   │
├─────────────────────────────────────────┤
│                                          │
│ [+] Add Row                              │
│                                          │
│ Key: image      Type: [File ▼]          │
│ Value: [Choose File] food_6.png          │
│                                          │
│ Key: name       Type: [Text ▼]          │
│ Value: Nasi Goreng Spesial               │
│                                          │
│ Key: description Type: [Text ▼]         │
│ Value: Nasi goreng dengan bumbu istimewa │
│                                          │
│ Key: price      Type: [Text ▼]          │
│ Value: 25000                             │
│                                          │
│ Key: category   Type: [Text ▼]          │
│ Value: Main Course                       │
│                                          │
└─────────────────────────────────────────┘
```

---

✅ Setelah berhasil, file gambar akan tersimpan di folder `backend/uploads/`
