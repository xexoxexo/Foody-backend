import mongoose from "mongoose";

export const connectDB = async () => {
    await mongoose.connect('mongodb+srv://ixtsukifoody:1122334455@cluster0.pykzs5o.mongodb.net/food-del').then(()=>console.log("DB Connected"));
}