# 🛒 Grocery Price Comparison API - Go

REST API ב-Go להשוואת מחירי מזון בישראל.

## ✨ תכונות

- 🚀 **מהיר וקל משקל** - בנוי עם Go ו-Gin framework
- 🔌 **REST API** - ממשקים פשוטים וברורים
- 🌐 **CORS מופעל** - תמיכה בבקשות מכל מקור
- 📊 **נתוני מדגם** - מוצרים, חנויות ומחירים
- 🏥 **Health Check** - endpoint לבדיקת תקינות

## 🚀 התקנה והרצה

### דרישות מקדימות
- Go 1.21 ומעלה

### התקנה

```bash
# Clone the repository
git clone https://github.com/EdenElad/grocery-api-go.git
cd grocery-api-go

# Install dependencies
go mod download

# Run the server
go run main.go
```

השרת ירוץ על http://localhost:8080

## 📡 API Endpoints

### Products
```http
GET /api/products
```
מחזיר רשימת מוצרים

### Stores
```http
GET /api/stores
```
מחזיר רשימת חנויות

### Prices
```http
GET /api/prices
```
מחזיר רשימת מחירים

### Health Check
```http
GET /api/health
```
בדיקת תקינות השרת

## 📦 Response Format

כל ה-endpoints מחזירים JSON בפורמט הבא:

```json
{
  "success": true,
  "data": [...],
  "count": 10
}
```

## 🛠️ טכנולוגיות

- **Go** - שפת התכנות
- **Gin** - Web framework
- **Gin-CORS** - CORS middleware

## 📝 דוגמאות שימוש

### cURL
```bash
# Get all products
curl http://localhost:8080/api/products

# Get all stores
curl http://localhost:8080/api/stores

# Health check
curl http://localhost:8080/api/health
```

### JavaScript/Fetch
```javascript
fetch('http://localhost:8080/api/products')
  .then(res => res.json())
  .then(data => console.log(data));
```

## 🔮 תכנון עתידי

- [ ] חיבור למסד נתונים
- [ ] אימות משתמשים
- [ ] חיפוש ופילטור מתקדם
- [ ] Cache layer
- [ ] Docker support
- [ ] CI/CD pipeline

## 📝 רישיון

MIT

---

🤖 נוצר בעזרת [Claude Code](https://claude.com/claude-code)
