CREATE TABLE IF NOT EXISTS counts (
  day TEXT NOT NULL, country TEXT NOT NULL, event TEXT NOT NULL, total INTEGER NOT NULL,
  PRIMARY KEY (day, country, event)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS seen (
  day TEXT NOT NULL, visitor TEXT NOT NULL, country TEXT NOT NULL,
  PRIMARY KEY (day, visitor)
) WITHOUT ROWID;
CREATE TRIGGER IF NOT EXISTS first_visit AFTER INSERT ON seen BEGIN
  INSERT INTO counts(day,country,event,total) VALUES (NEW.day,NEW.country,'visitor',1)
  ON CONFLICT(day,country,event) DO UPDATE SET total=total+1;
END;
CREATE VIEW IF NOT EXISTS daily_report AS
  SELECT day, SUM(CASE WHEN event='page_view' THEN total ELSE 0 END) AS page_views,
         SUM(CASE WHEN event='visitor' THEN total ELSE 0 END) AS visitors,
         SUM(CASE WHEN event='install' THEN total ELSE 0 END) AS install_clicks
  FROM counts GROUP BY day ORDER BY day DESC;
CREATE VIEW IF NOT EXISTS region_report AS
  SELECT day, country, SUM(CASE WHEN event='page_view' THEN total ELSE 0 END) AS page_views,
         SUM(CASE WHEN event='visitor' THEN total ELSE 0 END) AS visitors
  FROM counts WHERE event IN ('page_view','visitor')
  GROUP BY day, country ORDER BY day DESC, visitors DESC;
CREATE VIEW IF NOT EXISTS click_report AS
  SELECT day, event, SUM(total) AS clicks
  FROM counts WHERE event NOT IN ('page_view','visitor')
  GROUP BY day, event ORDER BY day DESC, clicks DESC;
