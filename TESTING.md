# Testing Statter

This guide helps you set up a test PostgreSQL database to explore Statter's features.

## Option 1: Using Docker (Recommended)

### Start PostgreSQL Container

```bash
# Start Docker Desktop first, then run:

docker run -d \
  --name statter-test-db \
  -e POSTGRES_PASSWORD=testpass123 \
  -e POSTGRES_USER=testuser \
  -e POSTGRES_DB=testdb \
  -p 5432:5432 \
  postgres:15-alpine

# Wait a few seconds for PostgreSQL to start
sleep 5

# Load test data
docker exec -i statter-test-db psql -U testuser -d testdb < test-data.sql
```

### Connect Statter

```bash
# Build statter
make build

# Run statter
./bin/statter postgresql://testuser:testpass123@localhost:5432/testdb
```

### Cleanup

```bash
# Stop and remove the container
docker stop statter-test-db
docker rm statter-test-db
```

## Option 2: Using Existing PostgreSQL

If you have PostgreSQL installed locally:

```bash
# Create test database
createdb testdb

# Load test data
psql testdb < test-data.sql

# Run statter
./bin/statter postgresql://localhost:5432/testdb
```

## What's in the Test Database?

The test database contains a sample **e-commerce schema** with:

### Tables (10)
1. **suppliers** - Product suppliers with contact information
2. **categories** - Product categories (with self-referential parent-child relationships)
3. **products** - Product catalog with prices and SKUs
4. **inventory** - Stock levels and reorder tracking
5. **addresses** - Customer and shipping addresses
6. **customers** - Customer profiles
7. **orders** - Order history with statuses
8. **order_items** - Individual items in orders
9. **reviews** - Product reviews and ratings

### Materialized View
- **product_stats** - Aggregated statistics per product

### Relationships
- **9 foreign key relationships** demonstrating 1:N and N:1 cardinality
- **Self-referential** relationship in categories table
- **Cascade** and **restrict** delete rules

### Indexes
- **Primary keys** on all tables
- **Unique indexes** on emails and SKUs
- **Composite indexes** for name searches
- **Conditional index** for low stock items
- **Partial index** for active products

### Constraints
- **CHECK constraints** for email validation, rating ranges, status values
- **UNIQUE constraints** for one review per customer per product
- **NOT NULL** constraints on required fields

### Sample Data
- 4 suppliers
- 7 categories
- 10 products with inventory
- 8 addresses across different countries
- 8 customers
- 10 orders with 18 order items
- 10 product reviews

## Testing Features

Once connected, try these features:

### 1. Database Discovery
- The header shows "testdb" in the database dropdown
- If you have other databases, you can switch between them

### 2. Table List View
- **Search**: Type "order" to filter tables
- **Sort**: Switch between Name, Size, and Rows
- **Click**: Select any table to see details

### 3. Table Details
Click on "products" table and explore:
- **Columns tab**: See PK, FK, UNIQUE badges
- **Indexes tab**: 4 indexes including unique SKU index
- **Constraints tab**: CHECK constraints for price validation
- **Stats tab**: See scan counts and tuple statistics

### 4. Foreign Key Navigation
- Click "products" table
- In Columns tab, notice "category_id" has FK badge
- The foreign key points to `categories.id`

### 5. ER Diagram
- Switch to "ER Diagram" view
- See visual representation of all table relationships
- Zoom and pan around the diagram
- Each node shows table name, schema, and first few columns
- Relationships show cardinality (1:1 or N:1)

### 6. Complex Relationships
Explore tables with multiple relationships:
- **products**: References categories AND suppliers
- **orders**: References customers AND addresses
- **order_items**: References orders AND products

### 7. Materialized View
- The "product_stats" view appears in the table list
- It aggregates data from multiple tables
- Type is shown as "materialized_view"

## Performance Testing

The test dataset is intentionally small (< 200 total rows). To test performance with larger datasets:

```sql
-- Add more sample data (run in psql)

-- Add 1000 more products
INSERT INTO products (name, category_id, supplier_id, price, cost, sku)
SELECT
    'Product ' || generate_series,
    (random() * 6 + 1)::int,
    (random() * 3 + 1)::int,
    (random() * 1000 + 10)::numeric(10,2),
    (random() * 500 + 5)::numeric(10,2),
    'SKU-' || generate_series
FROM generate_series(11, 1010);

-- Add inventory for new products
INSERT INTO inventory (product_id, quantity, reorder_level)
SELECT id, (random() * 500)::int, 10
FROM products WHERE id > 10;

-- Refresh materialized view
REFRESH MATERIALIZED VIEW product_stats;

-- Run ANALYZE to update statistics
ANALYZE;
```

Then refresh Statter to see the updated data!

## Troubleshooting

**Can't connect to database?**
- Check Docker is running: `docker ps`
- Check PostgreSQL is ready: `docker logs statter-test-db`
- Verify port 5432 is not in use: `lsof -i :5432`

**Empty tables?**
- Re-run the seed script: `docker exec -i statter-test-db psql -U testuser -d testdb < test-data.sql`

**Statter shows "Frontend not embedded"?**
- Build the frontend first: `make build-frontend`
- Or use development mode: `make dev-frontend` and `make dev-backend`
