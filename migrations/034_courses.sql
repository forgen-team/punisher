-- 지금 듣는 코스: 한 번에 하나. 고를 때마다 한 줄 더하고 가장 나중 줄이 지금 코스다(언제 무엇을 들었는지 기록으로 남는다).
-- course_id: 'area-<영역>'(기본 코스) 또는 'chapter-<챕터 id>'(내가 만든 코스). 새 표만 만든다.
CREATE TABLE user_course_selections (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      TEXT NOT NULL,
    course_id    TEXT NOT NULL,
    selected_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE INDEX idx_user_course_selections_user ON user_course_selections (user_id, id DESC);
