import express from "express"
import { addFood } from "../controllers/foodcontroller.js"
import multer from "multer"

const foodRouter = express.Router();

// ImageStorage Engine

const storage = multer.diskStorage({
    destination: "uploads",
    filename: (req, file, cb) => {
        return req, file, cb(null, `${Date.now()}${file.originalname}`)
    }
})

const upload = multer({ storage: storage })

foodRouter.post("/add", upload.single("file"), addFood)





export default foodRouter;