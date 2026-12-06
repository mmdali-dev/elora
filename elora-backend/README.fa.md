# مستندات API دایرکتوری کسب‌وکار Elora

مستندات فارسی و مثال `curl` برای همه endpointها.

## فهرست

- [شروع سریع](#شروع-سریع)
- [احراز هویت](#احراز-هویت)
- [مدیریت حساب](#مدیریت-حساب)
- [مدیا و نمونه‌کار](#مدیا-و-نمونهکار)
- [بخش عمومی](#بخش-عمومی)
- [سلامت و Swagger](#سلامت-و-swagger)
- [لاگ‌ها](#لاگها)
- [قالب پاسخ‌ها و خطاها](#قالب-پاسخها-و-خطاها)
- [محدودیت‌ها و اعتبارسنجی](#محدودیتها-و-اعتبارسنجی)

## شروع سریع

آدرس پایه:

```bash
BASE=http://localhost:8080
```

ثبت‌نام:

```bash
curl -s -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d '{"phone":"09121234567","password":"a-strong-example-password"}'
```

گرفتن توکن از پاسخ با `jq`:

```bash
TOKEN=$(curl -s -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d '{"phone":"09121234567","password":"a-strong-example-password"}' \
  | jq -r '.data.access_token')
```

از این به بعد توکن را در هدر بفرستید:

```bash
-H "Authorization: Bearer $TOKEN"
```

> `jq` اختیاری است. می‌توانید مقدار `access_token` را دستی از پاسخ بردارید.

## احراز هویت

### `POST /api/v1/auth/register`

ساخت حساب و پروفایل خالی کسب‌وکار به‌صورت اتمیک.

```bash
curl -s -X POST "$BASE/api/v1/auth/register" \
  -H 'Content-Type: application/json' \
  -d '{
    "phone": "09121234567",
    "password": "a-strong-example-password"
  }'
```

شماره موبایل محلی یا بین‌المللی به E.164 تبدیل می‌شود. هر دو شکل زیر یک حساب هستند:

```text
09121234567
+989121234567
```

پاسخ موفق `201`:

```json
{
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "token_type": "Bearer",
    "expires_in": 3600,
    "expires_at": "2026-11-19T10:00:00Z",
    "account": {
      "id": 1,
      "phone": "+989121234567",
      "created_at": "2026-11-19T09:00:00Z",
      "updated_at": "2026-11-19T09:00:00Z",
      "profile": {
        "id": 1,
        "display_name": "",
        "business_phone": "",
        "bio": "",
        "categories": [],
        "brand_image": null,
        "portfolio_count": 0,
        "created_at": "2026-11-19T09:00:00Z",
        "updated_at": "2026-11-19T09:00:00Z"
      }
    }
  }
}
```

خطاها:

- `400` شماره یا رمز نامعتبر.
- `409` شماره قبلاً ثبت شده.
- `415` بدنه JSON نیست.
- `429` محدودیت نرخ ثبت‌نام.

### `POST /api/v1/auth/login`

ورود با شماره و رمز.

```bash
curl -s -X POST "$BASE/api/v1/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{
    "phone": "+989121234567",
    "password": "a-strong-example-password"
  }'
```

پاسخ موفق `200` با همان ساختار پاسخ ثبت‌نام.

خطای `401` برای شماره ناشناس و رمز اشتباه یکسان است:

```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid phone or password."
  }
}
```

## مدیریت حساب

### `GET /api/v1/me`

اطلاعات حساب واردشده و پروفایل خصوصی.

```bash
curl -s "$BASE/api/v1/me" \
  -H "Authorization: Bearer $TOKEN"
```

پاسخ `200` شامل `data.phone` است. شماره ورود فقط در پاسخ‌های خصوصی می‌آید.

### `PATCH /api/v1/me/profile`

به‌روزرسانی جزئی پروفایل. همه فیلدها اختیاری‌اند.

```bash
curl -s -X PATCH "$BASE/api/v1/me/profile" \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "display_name": "استودیو نمونه",
    "business_phone": "02112345678",
    "bio": "معرفی کوتاه کسب‌وکار.",
    "category_ids": [1, 3]
  }'
```

قواعد PATCH:

- فیلد حذف‌شده تغییر نمی‌کند.
- `category_ids: []` همه دسته‌ها را پاک می‌کند.
- ارسال `category_ids` کل مجموعه دسته‌ها را جایگزین می‌کند.
- شناسه دسته ناموجود باعث `400` و rollback کل تغییرات می‌شود.
- `bio: ""` و `business_phone: ""` مقدار را پاک می‌کنند.
- `display_name: ""` پروفایل را از حالت عمومی خارج می‌کند.
- فیلد ناشناخته یا `null` خطای `400` می‌دهد.

پاسخ `200` پروفایل به‌روزشده:

```json
{
  "data": {
    "id": 1,
    "display_name": "استودیو نمونه",
    "business_phone": "+982112345678",
    "bio": "معرفی کوتاه کسب‌وکار.",
    "categories": [
      {"id": 1, "slug": "photography", "name": "Photography", "name_local": "عکاسی"},
      {"id": 3, "slug": "graphic-design", "name": "Graphic Design", "name_local": "طراحی گرافیک"}
    ],
    "brand_image": null,
    "portfolio_count": 0,
    "created_at": "2026-11-19T09:00:00Z",
    "updated_at": "2026-11-19T09:05:00Z"
  }
}
```

## مدیا و نمونه‌کار

### `PUT /api/v1/me/brand-image`

جایگزینی تصویر برند. فقط JPEG، PNG یا WebP.

```bash
curl -s -X PUT "$BASE/api/v1/me/brand-image" \
  -H "Authorization: Bearer $TOKEN" \
  -F 'file=@logo.png'
```

پاسخ `200` پروفایل با `brand_image` جدید. تصویر قبلی فقط بعد از موفقیت جایگزینی حذف می‌شود.

خطاها:

- `400` فایل ارسال نشده یا multipart نامعتبر.
- `413` حجم بیشتر از حد تصویر.
- `415` فرمت غیرمجاز یا محتوای جعلی.

### `DELETE /api/v1/me/brand-image`

حذف تصویر برند.

```bash
curl -s -X DELETE "$BASE/api/v1/me/brand-image" \
  -H "Authorization: Bearer $TOKEN"
```

پاسخ موفق `204` بدون بدنه. اگر تصویری وجود نداشته باشد `404`.

### `GET /api/v1/me/portfolio`

فهرست نمونه‌کارهای خود کاربر با صفحه‌بندی.

```bash
curl -s "$BASE/api/v1/me/portfolio?page=1&limit=20" \
  -H "Authorization: Bearer $TOKEN"
```

پاسخ `200`:

```json
{
  "data": [
    {
      "id": 10,
      "portfolio_media_id": 3,
      "media_type": "image",
      "mime_type": "image/png",
      "size": 102400,
      "url": "/media/portfolio/00000000-0000-0000-0000-000000000000.png",
      "created_at": "2026-11-19T09:10:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_previous": false
  }
}
```

### `POST /api/v1/me/portfolio`

افزودن یک آیتم نمونه‌کار. هر درخواست یک فایل. تعداد آیتم‌ها محدودیت lifetime ندارد.

تصویر:

```bash
curl -s -X POST "$BASE/api/v1/me/portfolio" \
  -H "Authorization: Bearer $TOKEN" \
  -F 'file=@photo.jpg'
```

ویدیو:

```bash
curl -s -X POST "$BASE/api/v1/me/portfolio" \
  -H "Authorization: Bearer $TOKEN" \
  -F 'file=@clip.mp4'
```

پاسخ موفق `201`:

```json
{
  "data": {
    "id": 11,
    "portfolio_media_id": 4,
    "media_type": "video",
    "mime_type": "video/mp4",
    "size": 2048000,
    "url": "/media/portfolio/00000000-0000-0000-0000-000000000000.mp4",
    "created_at": "2026-11-19T09:12:00Z"
  }
}
```

### `DELETE /api/v1/me/portfolio/:media_id`

حذف یک آیتم نمونه‌کار. مالکیت از توکن گرفته می‌شود. برای مسیر حذف فقط از `portfolio_media_id` در فهرست خصوصی یا پاسخ بارگذاری استفاده کنید. فیلد `id` شناسهٔ فایل است، نه شناسهٔ نمونه‌کار. فهرست عمومی شناسهٔ حذف را برنمی‌گرداند.

```bash
curl -s -X DELETE "$BASE/api/v1/me/portfolio/4" \
  -H "Authorization: Bearer $TOKEN"
```

پاسخ موفق `204`. آیتم کاربر دیگر یا آیتم ناموجود `404` می‌دهد.

## بخش عمومی

### `GET /api/v1/categories`

فهرست دسته‌های پیش‌فرض.

```bash
curl -s "$BASE/api/v1/categories"
```

پاسخ `200`:

```json
{
  "data": [
    {"id": 1, "slug": "photography", "name": "Photography", "name_local": "عکاسی"},
    {"id": 2, "slug": "videography", "name": "Videography", "name_local": "فیلم‌برداری"}
  ]
}
```

### `GET /api/v1/profiles`

جست‌وجوی عمومی در نام برند با صفحه‌بندی.

```bash
curl -s "$BASE/api/v1/profiles?q=studio&page=1&limit=20"
```

پارامترها:

- `q` اختیاری. جست‌وجوی substring روی `display_name`. حداکثر ۲۰۰ کاراکتر.
- `page` پیش‌فرض `1`.
- `limit` پیش‌فرض `20`، حداکثر `100`.

پاسخ `200`:

```json
{
  "data": [
    {
      "id": 1,
      "display_name": "Example Studio",
      "business_phone": "+982112345678",
      "bio": "A short introduction.",
      "categories": [],
      "brand_image": null,
      "portfolio_count": 3,
      "created_at": "2026-11-19T09:00:00Z",
      "updated_at": "2026-11-19T09:05:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 1,
    "total_pages": 1,
    "has_next": false,
    "has_previous": false
  }
}
```

فقط پروفایل‌هایی که `display_name` بعد از trim خالی نیست در نتایج می‌آیند. شماره ورود حساب هرگز در این پاسخ نیست.

### `GET /api/v1/profiles/random`

کشف تصادفی با ترتیب deterministic و seed.

صفحه اول بدون seed:

```bash
curl -s "$BASE/api/v1/profiles/random?page=1&limit=5"
```

پاسخ شامل `meta.seed` است:

```json
{
  "data": [],
  "meta": {
    "page": 1,
    "limit": 5,
    "total": 0,
    "total_pages": 0,
    "has_next": false,
    "has_previous": false,
    "seed": "123456789012345678"
  }
}
```

دو صفحه با همان seed:

```bash
SEED=$(curl -s "$BASE/api/v1/profiles/random?page=1&limit=5" | jq -r '.meta.seed')

curl -s "$BASE/api/v1/profiles/random?seed=$SEED&page=1&limit=5"
curl -s "$BASE/api/v1/profiles/random?seed=$SEED&page=2&limit=5"
```

قواعد seed:

- عدد صحیح مثبت ۶۳ بیتی به شکل رشته decimal.
- حذف seed یعنی ساخت seed جدید و برگرداندن آن در `meta.seed`.
- همان seed و همان دیتاست یعنی همان ترتیب.
- seed جدید یعنی ترتیب جدید.
- این روش شناسه‌های واجد شرایط را scan می‌کند و برای دیتاست MVP مناسب است.

### `GET /api/v1/profiles/:profile_id`

جزئیات پروفایل عمومی.

```bash
curl -s "$BASE/api/v1/profiles/1"
```

پاسخ `200` همان ساختار `ProfilePublic`. پروفایل ناقص یا ناموجود `404`.

### `GET /api/v1/profiles/:profile_id/portfolio`

نمونه‌کارهای عمومی یک پروفایل با صفحه‌بندی.

```bash
curl -s "$BASE/api/v1/profiles/1/portfolio?page=1&limit=20"
```

پاسخ `200` مثل فهرست نمونه‌کار، با `meta`. پروفایل ناقص `404`.

## سلامت و Swagger

### `GET /healthz`

بررسی اتصال دیتابیس.

```bash
curl -s "$BASE/healthz"
```

پاسخ سالم:

```json
{"status":"ok"}
```

اگر دیتابیس در دسترس نباشد `503`.

### Swagger UI

```text
http://localhost:8080/swagger/
```

مشخصات OpenAPI:

```bash
curl -s "$BASE/swagger/doc.json"
```

## لاگ‌ها

در حالت توسعه لاگ‌ها به‌صورت متنی و خوانا چاپ می‌شوند. در `APP_ENV=production` خروجی JSON است.

```bash
LOG_LEVEL=info     # debug | info | warn | error
LOG_FORMAT=text    # text | json | خالی (خودکار)
```

هر درخواست شامل `method`، `path`، `status`، `duration`، `request_id` و `ip` است. درخواست‌های موفق `info`، خطاهای کلاینت `warn` و خطاهای سرور `error` هستند. مسیرهای `/healthz`، `/swagger` و `/media` فقط در `LOG_LEVEL=debug` نمایش داده می‌شوند.

## قالب پاسخ‌ها و خطاها

پاسخ موفق:

```json
{"data": {}}
```

پاسخ صفحه‌بندی‌شده:

```json
{
  "data": [],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 42,
    "total_pages": 3,
    "has_next": true,
    "has_previous": false
  }
}
```

خطا:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request.",
    "fields": {
      "phone": "Invalid phone number."
    }
  }
}
```

کدهای مهم:

- `200` موفق.
- `201` ساخته شد.
- `204` حذف موفق بدون بدنه.
- `400` ورودی نامعتبر.
- `401` توکن نامعتبر یا ورود اشتباه.
- `404` پیدا نشد.
- `405` متد مجاز نیست.
- `409` شماره تکراری.
- `413` حجم بیش از حد.
- `415` نوع محتوا یا فایل مجاز نیست.
- `429` محدودیت نرخ.
- `503` دیتابیس در دسترس نیست.

## محدودیت‌ها و اعتبارسنجی

- نام نمایشی: حداکثر ۱۰۰ کاراکتر Unicode.
- بیوگرافی: حداکثر ۲۰۰۰ کاراکتر Unicode.
- رمز عبور: حداقل ۱۰ کاراکتر، حداکثر ۷۲ بایت.
- شماره حساب و شماره تماس کسب‌وکار جدا هستند.
- شماره‌ها به E.164 تبدیل می‌شوند. منطقه پیش‌فرض `IR`.
- تصاویر برند: JPEG، PNG، WebP. حداکثر ۵ MiB.
- تصاویر نمونه‌کار: JPEG، PNG، WebP. حداکثر ۵ MiB.
- ویدیوهای نمونه‌کار: MP4، WebM. حداکثر ۵۰ MiB.
- حداکثر کل بدنه درخواست: ۵۵ MiB.
- محتوای فایل sniff و decode می‌شود. SVG، HTML و فایل اجرایی رد می‌شوند.
- توکن دسترسی پیش‌فرض ۱ ساعت است. refresh token و logout وجود ندارد.
- محدودیت نرخ ورود: ۱۰ درخواست در دقیقه برای هر IP.
- محدودیت نرخ ثبت‌نام: ۵ درخواست در دقیقه برای هر IP.
- پروفایل فقط وقتی عمومی می‌شود که `display_name` بعد از trim خالی نباشد.
- فهرست نمونه‌کار در پاسخ پروفایل فقط `portfolio_count` دارد؛ برای آیتم‌ها از endpoint اختصاصی استفاده کنید.

## تست و فاز

```bash
go test ./... -count=1
go test ./internal/app -run '^$' -fuzz=FuzzHTTPRequests -fuzztime=10s
```

در شروع برنامه، فایل‌های مدیای یتیم که رکورد دیتابیس ندارند پاک می‌شوند. این کار بازیابی پس از کرش بین ذخیره فایل و commit دیتابیس را ممکن می‌کند.
