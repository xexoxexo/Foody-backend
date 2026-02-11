import { error } from "console";
import foodModel from "../models/foodmodel.js";
import fs from 'fs'


//add food item 

const addFood = async (req, res) => {

    // Validasi: Pastikan file terupload
    if (!req.file) {
        return res.json({
            success: false,
            message: "Image file is required. Please upload an image."
        });
    }

    // Validasi: Pastikan semua field terisi
    const { name, description, price, category } = req.body;
    if (!name || !description || !price || !category) {
        return res.json({
            success: false,
            message: "All fields are required (name, description, price, category)"
        });
    }

    let image_filename = `${req.file.filename}`;

    const food = new foodModel({
        name: req.body.name,
        description: req.body.description,
        price: req.body.price,
        category: req.body.category,
        image: image_filename
    })

    try {
        await food.save();
        res.json({ success: true, message: "Food Added Successfully", data: food })
    } catch (error) {
        console.log(error)
        res.json({ success: false, message: "Database Error", error: error.message })
    }

}

export { addFood }