require('dotenv').config();
const express = require('express');
const mysql = require('mysql2/promise');
const path = require('path');

const app = express();
const port = 3000;

app.use(express.static(path.join(__dirname, 'public')));
app.set('views', path.join(__dirname, 'views'));
app.set('view engine', 'ejs');

const pool = mysql.createPool({
    host: process.env.DB_HOST,
    user: process.env.DB_USER,
    password: process.env.DB_PASSWORD,
    database: process.env.DB_NAME,
});

// Logging middleware
app.use((req, res, next) => {
    // Output timestamp, HTTP method and URL, user agent
    console.log(`${new Date().toISOString()} ${req.method} ${req.url} ${req.socket.remoteAddress} ${req.get('User-Agent')}`);
    next();
});

// Home route to render the home page
app.get('/', async (req, res) => {
    const [results, fields] = await pool.query('SELECT DISTINCT DATE(published) as published_date FROM item ORDER BY published_date DESC');
    const dates = results.map(result => {
        const date = new Date(result.published_date);
        const formattedDate = `${date.getFullYear()}-${('0' + (date.getMonth()+1)).slice(-2)}-${('0' + date.getDate()).slice(-2)}`;
        return formattedDate;
    });
    const [sourceResults, sourceFields] = await pool.query(`
        SELECT origin.id, origin.title, MAX(item.published) as latest_published
        FROM origin JOIN item ON origin.id = item.origin_id
        GROUP BY origin.id, origin.title
        ORDER BY latest_published DESC
    `);
    const sources = sourceResults.map(result => ({
        id: result.id,
        title: result.title,
        latestPublished: result.latest_published,
    }));

    res.render('index', { dates: dates, sources: sources });
});


// Get the news items by date
app.get('/news/date/:date', async (req, res) => {
    const date = req.params.date;
    const [results, fields] = await pool.query('SELECT * FROM news_view WHERE DATE(published) = ? ORDER BY origin_title', [date]);
  
    // Group news items by origin title
    const newsByOrigin = results.reduce((groups, item) => {
      const key = item.origin_title;
      if (!groups[key]) {
        groups[key] = [];
      }
      groups[key].push(item);
      return groups;
    }, {});
  
    res.render('news', { date, newsByOrigin });
  });
  
// Route to get news by data source (origin)
app.get('/news/source/:originId', async (req, res) => {
    const originId = req.params.originId;

    try {
        const [rows] = await pool.query(`
            SELECT item.title, item.summarizedByAI, origin.title AS origin, DATE(item.published) as published_date, item.url as url
            FROM item JOIN origin ON item.origin_id = origin.id
            WHERE item.origin_id = ?
            ORDER BY item.published DESC`, [originId]
        );

        // Group news items by published date
        const newsByDate = rows.reduce((groups, item) => {
            const date = new Date(item.published_date);
            const formattedDate = `${date.getFullYear()}-${('0' + (date.getMonth()+1)).slice(-2)}-${('0' + date.getDate()).slice(-2)}`;
            if (!groups[formattedDate]) {
                groups[formattedDate] = [];
            }
            groups[formattedDate].push(item);
            return groups;
        }, {});

        res.render('source', { originTitle: rows[0].origin, newsByDate });
    } catch (err) {
        res.status(500).send(err.message);
    }
});


app.listen(port, () => {
    console.log(`App running on http://localhost:${port}`);
});
