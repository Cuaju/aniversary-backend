import "dotenv/config";
import express from "express";
import cors from "cors";
import cookieParser from "cookie-parser";
import jwt from "jsonwebtoken";
import { PrismaClient } from "@prisma/client";
import { PrismaPg } from "@prisma/adapter-pg";

const adapter = new PrismaPg({
  connectionString: process.env.DATABASE_RUNTIME_URL,
});

const prisma = new PrismaClient({ adapter });
const app = express();

app.use(cors({
  origin: process.env.FRONTEND_ORIGIN,
  credentials: true
}));
app.use(express.json({ limit: "2mb" }));
app.use(cookieParser());

function signToken(user) {
  return jwt.sign(
    { sub: user.id, displayName: user.displayName },
    process.env.JWT_SECRET,
    { expiresIn: "30d" }
  );
}

function readUser(req) {
  const token = req.cookies.session;
  if (!token) return null;

  try {
    return jwt.verify(token, process.env.JWT_SECRET);
  } catch {
    return null;
  }
}

app.post("/auth/login", async (req, res) => {
  const { displayName, password } = req.body;

  if (!displayName || !password) {
    return res.status(400).json({ message: "displayName and password are required" });
  }

  if (password !== process.env.APP_SHARED_PASSWORD) {
    return res.status(401).json({ message: "invalid password" });
  }

  const user = await prisma.user.upsert({
    where: { displayName },
    update: {},
    create: { displayName }
  });

  const token = signToken(user);

  res.cookie("session", token, {
    httpOnly: true,
    sameSite: "lax",
    secure: true,
    maxAge: 1000 * 60 * 60 * 24 * 30
  });

  return res.json({
    user: {
      id: user.id,
      displayName: user.displayName
    }
  });
});

app.get("/auth/session", (req, res) => {
  const user = readUser(req);

  if (!user) {
    return res.status(401).json({ authenticated: false });
  }

  return res.json({
    authenticated: true,
    user: {
      id: user.sub,
      displayName: user.displayName
    }
  });
});

app.post("/auth/logout", (_req, res) => {
  res.clearCookie("session");
  return res.json({ ok: true });
});

app.listen(process.env.PORT, () => {
  console.log(`auth-service listening on http://localhost:${process.env.PORT}`);
});