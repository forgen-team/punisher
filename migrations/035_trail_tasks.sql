-- 파고든 길(몇 단계든)과 단계별 실무 과제. 열·표 추가만.
-- last_opened_at: 같은 강의로 다시 파고들면 여기가 바뀐다(created_at 은 처음 파고든 때 — 기록용).
-- closed_at: 원 강의로 돌아온 때. 비어 있으면 지금 파고드는 중인 길이다.
ALTER TABLE lecture_links ADD COLUMN last_opened_at TEXT NOT NULL DEFAULT '';
ALTER TABLE lecture_links ADD COLUMN closed_at TEXT;
UPDATE lecture_links SET last_opened_at = created_at WHERE last_opened_at = '';

-- 내가 만든 코스의 실무 과제(설계 때 함께 만든다). 기본 코스의 과제는 curriculum/tasks 에 있다.
ALTER TABLE chapters ADD COLUMN task TEXT NOT NULL DEFAULT '{}';

CREATE TABLE IF NOT EXISTS user_course_tasks (
    user_id     TEXT NOT NULL,
    course_id   TEXT NOT NULL,
    task_key    TEXT NOT NULL,
    note        TEXT NOT NULL DEFAULT '',
    done_at     TEXT,
    updated_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    PRIMARY KEY (user_id, course_id, task_key)
);
