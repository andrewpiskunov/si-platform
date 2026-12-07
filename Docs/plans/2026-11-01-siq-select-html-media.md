# SIQ select, HTML и подготовка медиа

> **For agentic workers:** Use superpowers:executing-plans to implement task-by-task; verify behavior with real package data and a fresh review before completion.

**Goal:** дать пользователю провести «Банановую солянку №23» через существующий публичный адрес, сохранив выбор вариантов и медиа.

**Architecture:** сохраняем SIQ без преобразования в устную игру. Компилятор переносит `answerType=select` и текстовые `answerOptions` в серверную спецификацию; клиент показывает варианты и отправляет ID, сервер проверяет ID. HTML — ограниченный локальный ресурс с приватной выдачей и sandbox без scripts/same-origin. Существующая изолированная Linux-обработка готовит изображения, аудио и видео.

**Tech Stack:** Go 1.27.3, PostgreSQL 18, SvelteKit 3, Node >=22.17, Docker/FFmpeg/bubblewrap.

**Spec / выбранный подход:** пользователь выбрал полноценную поддержку приложения вместо упрощённой копии. Сохраняем текущую механику кнопки, ставок и оценки ведущим; поддержка произвольных авторских JS-сценариев не входит в контракт HTML. Исходный архив и существующие ревизии сохраняются.

## Global Constraints

- Приватные ответы, ключи объектов и будущие варианты не попадают в проекцию игроков до показа вопроса.
- Выбор содержит 2–12 текстовых вариантов с уникальными ID, каждый ID <=64 ASCII-символов, текст <=512 байт, сумма <=4096 байт; правильные ответы ссылаются на существующие ID.
- HTML <=2 MiB, UTF-8; iframe sandbox без scripts и same-origin, CSP ограничивает ресурсы локальными data URI. HTML никогда не вставляется в основной DOM приложения.
- Загрузка и выдача медиа используют существующие квоты, версии, проверку участия и подписи. Обработка в Linux остаётся изолированной.
- Текущий URL, БД, аккаунты и исходные архивы сохраняются; смена API требует остановки только нашего процесса.

## Review Focus

- Подделанный ID выбора отклоняется сервером; ответы других игроков скрыты до положенного этапа.
- Варианты видны после показа вопроса, включая восстановление и паузу; правильный вариант не помечен.
- Дубликаты, отсутствующие варианты, неизвестные правильные ID и переполненные поля отклоняются при компиляции и при прямом begin_question.
- HTML с JS, внешними изображениями и попыткой доступа к родителю остаётся изолированным.
- Старая загруженная версия сохраняется; новая подготовка не снимает реальные ошибки файла.

### Task 1: вопросы с выбором

**Files:** `internal/packs/validate.go`, `internal/playpack/compile.go`, `internal/game/v2_types.go`, `v2_question.go`, `v2_projection.go`, `web/src/lib/{game-v2.ts,GameActionForm.svelte,GameV2.svelte,QuestionEditor.svelte,QuestionPreview.svelte}`; отдельные тесты пакетов/компилятора/игрового ядра.

- [x] Написать и увидеть RED: валидный SIQ select проходит проверку и компиляцию, варианты видимы без правильного ID в проекции, произвольный текст вместо ID отклоняется.
- [x] Добавить `AnswerOption{ID,Text}`, `QuestionSpec.AnswerType/AnswerOptions`, `QuestionView.AnswerType/AnswerOptions`, общую структурную проверку в packs и независимую проверку движка.
- [x] Передавать выбранный ID существующей командой answer; отрисовать radio-кнопки и варианты на сцене/предпросмотре; сохранять параметры при редактировании.
- [x] Проверить Go-тесты и Svelte check/build, затем браузером выбрать ответ и оценить ведущим.

### Task 2: HTML как изолированный ресурс

**Files:** `internal/{packs/validate.go,siq/import.go,playpack/compile.go,media/html.go,ingest/media.go,library/media.go,game/v2_media.go}`, `web/src/lib/{HtmlContent.svelte,MediaPlayer.svelte,PreparedPreview.svelte,media-model.ts}` и соответствующие тесты.

- [x] Написать и увидеть RED: локальный Html/*.html сохраняется, компилируется как приватный ресурс, размер/UTF-8 проверяются, неизвестные типы остаются ошибками.
- [x] Подготовить HTML без исполнения, с ограниченным размером и content key; пройти существующий MediaLookup и выдачу tickets.
- [x] Fetch HTML через подписанную выдачу и показывать через sandboxed srcdoc с CSP; подтвердить в браузере отсутствие доступа к parent/выполнения scripts.
- [x] Прогнать относящиеся тесты и проверку удаления доступа.

### Task 3: запуск и реальный пакет

**Files:** оперативные файлы `.local/main-20261101`, документация запуска при необходимости.

- [x] Собрать Linux API, проверить FFmpeg/bubblewrap в существующем runtime image и включить MEDIA_DISABLED=false.
- [x] Повторно подготовить сохранённый исходный пакет с прежним владельцем через штатную загрузку; сохранить исходную версию и архив.
- [x] Проверить все diagnostics реального пакета; провести выбор и HTML на SIQ-фикстуре, изображение и аудио/видео — на медиа-фикстуре, с двумя браузерными участниками через публичный URL.
- [x] Выполнить Go suite с тестовой PostgreSQL, web check/test/build, существующий smoke; получить отдельное ревью и проверить замечания.

## Result

- Original pack `1e7e572f7c998c0e022ff39bd7700109`: revision 2, 116 assets, no compatibility/readiness issues; revision 1 retained.
- Public browser tests: choice/HTML (including reconnect and iframe isolation), media synchronization/pause/reconnect, smoke with 12 players.
- Review findings resolved: editor answer-type conversion, audio-only MP4 MIME normalization, delayed tracks and WebM tracks without individual durations.
- Operational runtime notes and logs: ignored `.local/main-20261101/RUNNING.md`.
