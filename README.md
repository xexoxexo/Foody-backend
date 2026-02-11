# Foody Backend - Node.js + MongoDB 🚀

Backend API untuk aplikasi Foody menggunakan Node.js, Express, dan MongoDB.

## Tech Stack

- **Node.js** & **Express.js** - Server framework
- **MongoDB** & **Mongoose** - Database & ODM
- **Multer** - File upload middleware
- **CORS** - Cross-origin resource sharing

## Setup & Instalasi

### 1. Install Dependencies
```bash
npm install
```

### 2. Struktur Folder
```
backend/
├── config/
│   └── db.js          # MongoDB connection
├── controllers/
│   └── foodcontroller.js  # Food CRUD logic
├── models/
│   └── foodmodel.js   # Food schema (Mongoose)
├── routes/
│   └── foodroute.js   # API routes
├── uploads/           # Uploaded images
├── server.js          # Entry point
└── package.json
```

### 3. Menjalankan Server

**Development mode (dengan nodemon):**
```bash
npm run server
```

Server akan berjalan di `http://localhost:4000`

## API Endpoints

### Food Management

#### 1. Add Food Item
- **Method**: `POST`
- **URL**: `http://localhost:4000/api/food/add`
- **Content-Type**: `multipart/form-data`
- **Body**:
  - `name` (String) - Nama makanan
  - `description` (String) - Deskripsi
  - `price` (Number) - Harga
  - `category` (String) - Kategori
  - `image` (File) - Gambar makanan

**Contoh Response:**
```json
{
  "success": true,
  "message": "Food Added"
}
```

#### 2. Get Uploaded Images
- **Method**: `GET`
- **URL**: `http://localhost:4000/images/{filename}`

## Testing dengan Postman/Thunder Client

1. Pilih method `POST`
2. URL: `http://localhost:4000/api/food/add`
3. Di tab **Body**, pilih **form-data**
4. Tambahkan field:
   - `name`: "Nasi Goreng Spesial"
   - `description`: "Nasi goreng dengan bumbu khas"
   - `price`: 25000
   - `category`: "Main Course"
   - `image`: [pilih file gambar]

## Troubleshooting

### Error: "Connection was refused by the server"
**Solusi**: Pastikan server sudah berjalan dengan `npm run server`

### Error: "Cannot find module"
**Solusi**: Jalankan `npm install` untuk menginstall dependencies

### Error saat upload gambar
**Solusi**: Pastikan folder `uploads/` ada di root directory

---

Dibuat dengan ❤️ oleh Tim Foody
