// app.js
require('dotenv').config();
const express = require('express');
const mysql = require('mysql2/promise');
const path = require('path');

// Initialize the app
const app = express();
const port = 3000;

// Use EJS as the template engine
app.use(express.static(path.join(__dirname, 'public')));
app.set('views', path.join(__dirname, 'views'));
app.set('view engine', 'ejs');

// Database connection
const db = mysql.createPool({
    host: process.env.DB_HOST,
    user: process.env.DB_USER,
    password: process.env.DB_PASSWORD,
    database: process.env.DB_NAME,
});

app.get('/', async (req, res) => {
    const page = parseInt(req.query.page) || 1;
    const pageSize = 5; // 1ページあたりの日数を設定
    const offset = (page - 1) * pageSize;

    const countSql = `
        SELECT COUNT(DISTINCT DATE(created_date)) as totalCount
        FROM news_view
    `;
    const sql = `
        SELECT nv.created_date, nv.origin_id, nv.origin_title, nv.title, nv.kind, nv.url, nv.products, nv.summarizedByAI
        FROM news_view nv
        JOIN (
            SELECT DISTINCT DATE(created_date) as createdDate
            FROM news_view
            ORDER BY createdDate DESC
            LIMIT ? OFFSET ?
        ) AS sub_dates ON DATE(nv.created_date) = sub_dates.createdDate
        ORDER BY nv.created_date DESC, nv.origin_title;
    `;

    try {
        const [[countResult]] = await db.query(countSql);
        const totalDates = countResult.totalCount;
        const maxPage = Math.ceil(totalDates / pageSize);

        const [rows] = await db.query(sql, [pageSize, offset]);
        const newsItemsGroupedByDate = rows.reduce((groups, item) => {
            const date = item.created_date.toISOString().split('T')[0];
            const origin_title = item.origin_title;

            if (!groups[date]) {
                groups[date] = {};
            }

            if (!groups[date][origin_title]) {
                groups[date][origin_title] = [];
            }

            groups[date][origin_title].push(item);
            return groups;
        }, {});

        res.render('index', { newsItemsGroupedByDate, page, maxPage, query: '' });
    } catch (err) {
        console.error(err);
        res.status(500).send('Server error');
    }
});

app.get('/source/:origin_id', async (req, res) => {
    const origin_id = req.params.origin_id;
    const page = parseInt(req.query.page) || 1;
    const pageSize = 5; // 1ページあたりの日数を設定
    const offset = (page - 1) * pageSize;

    let sql = `
        SELECT nv.created_date, nv.origin_id, nv.origin_title, nv.title, nv.kind, nv.url, nv.products, nv.summarizedByAI
        FROM news_view nv
        JOIN (
            SELECT DISTINCT DATE(created_date) as createdDate
            FROM news_view
            WHERE origin_id = ?
            ORDER BY createdDate DESC
            LIMIT ? OFFSET ?
        ) AS sub_dates ON DATE(nv.created_date) = sub_dates.createdDate
        WHERE nv.origin_id = ?
        ORDER BY nv.created_date DESC, nv.origin_title;
    `;

    try {
        const [rows] = await db.query(sql, [origin_id, pageSize, offset, origin_id]);
        const newsItemsGroupedByDate = rows.reduce((groups, item) => {
            const date = item.created_date.toISOString().split('T')[0];
            if (!groups[date]) {
                groups[date] = [];
            }
            groups[date].push(item);
            return groups;
        }, {});
        const origin_title = rows[0].origin_title;

        res.render('source', { newsItemsGroupedByDate, origin_id, origin_title, page });
    } catch (err) {
        console.error(err);
        res.status(500).send('Server error');
    }
});

app.get('/search', async (req, res) => {
    const searchQuery = req.query.query;
    const page = parseInt(req.query.page, 10) || 1;
    const itemsPerPage = 10;  // 1ページあたりの日数

    let countSql = `
        SELECT COUNT(DISTINCT DATE(created_date)) as totalDays
        FROM news_view
        WHERE products REGEXP ?
        OR title REGEXP ?
        OR summarizedByAI REGEXP ?
        OR content REGEXP ?
        OR author REGEXP ?
    `;

    let sql = `
        SELECT nv.*
        FROM news_view nv
        JOIN (
            SELECT DISTINCT DATE(created_date) as createdDate 
            FROM news_view
            WHERE products REGEXP ? OR title REGEXP ? OR summarizedByAI REGEXP ? OR content REGEXP ? OR author REGEXP ?
            ORDER BY createdDate DESC
            LIMIT ?, ?
        ) AS sub_dates ON DATE(nv.created_date) = sub_dates.createdDate
        WHERE products REGEXP ? OR title REGEXP ? OR summarizedByAI REGEXP ? OR content REGEXP ? OR author REGEXP ?
        ORDER BY nv.created_date DESC, nv.origin_title;
    `;

    const queryValue = `\\b${searchQuery}\\b`;  // \bは単語の境界を意味する正規表現です。


    try {
        const [[countResult]] = await db.query(countSql, [queryValue, queryValue, queryValue, queryValue, queryValue]);
        const totalDays = countResult.totalDays;
        const maxPage = Math.ceil(totalDays / itemsPerPage);

        const offset = (page - 1) * itemsPerPage;
        const [rows] = await db.query(sql, [queryValue, queryValue, queryValue, queryValue, queryValue, offset, itemsPerPage, queryValue, queryValue, queryValue, queryValue, queryValue]);

        const newsItemsGroupedByDate = rows.reduce((groups, item) => {
            const date = item.created_date.toISOString().split('T')[0];
            const origin_title = item.origin_title;

            if (!groups[date]) {
                groups[date] = {};
            }

            if (!groups[date][origin_title]) {
                groups[date][origin_title] = [];
            }

            groups[date][origin_title].push(item);
            return groups;
        }, {});

        res.render('index', { newsItemsGroupedByDate, page, maxPage, query: searchQuery });
    } catch (err) {
        console.error(err);
        res.status(500).send('Server error');
    }
});



app.listen(port, () => {
    console.log(`App running on http://localhost:${port}`);
});
