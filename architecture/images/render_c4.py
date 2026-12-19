#!/usr/bin/env python3
"""Render C4 Context and Container diagrams as SVG."""

from pathlib import Path

OUT = Path(__file__).resolve().parent

FONT = "Helvetica Neue, Arial, sans-serif"


def svg_header(width: int, height: int, title: str) -> str:
    return f'''<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}">
  <title>{title}</title>
  <rect width="100%" height="100%" fill="#ffffff"/>
  <defs>
    <marker id="arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse">
      <path d="M 0 0 L 10 5 L 0 10 z" fill="#1b4f72"/>
    </marker>
  </defs>
'''


def text(x, y, value, size=14, weight="400", fill="#1b1b1b", anchor="middle"):
    return (
        f'<text x="{x}" y="{y}" font-family="{FONT}" font-size="{size}" '
        f'font-weight="{weight}" fill="{fill}" text-anchor="{anchor}">{value}</text>'
    )


def box(x, y, w, h, fill, stroke, title, lines, title_fill="#1b1b1b", line_fill="#333333"):
    parts = [
        f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="8" fill="{fill}" stroke="{stroke}" stroke-width="2"/>',
        text(x + w / 2, y + 26, title, 18, "700", title_fill),
    ]
    for i, line in enumerate(lines):
        parts.append(text(x + w / 2, y + 48 + i * 18, line, 13, "400", line_fill))
    return "\n  ".join(parts)


def arrow(x1, y1, x2, y2):
    return (
        f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="#1b4f72" '
        f'stroke-width="2" marker-end="url(#arrow)"/>'
    )


def label(x, y, lines, size=12):
    parts = []
    for i, line in enumerate(lines):
        parts.append(text(x, y + i * 15, line, size, "400", "#1b4f72"))
    return "\n  ".join(parts)


def context() -> str:
    w, h = 1400, 860
    parts = [svg_header(w, h, "C4 Context — Квартирник")]
    parts.append(text(40, 42, "C4 Context · Квартирник", 28, "700", anchor="start"))
    parts.append(
        text(
            40,
            68,
            "Система как один блок, пользователи, внешние системы и граница ответственности команды.",
            15,
            fill="#444444",
            anchor="start",
        )
    )

    people = [
        (80, "Арендодатель", ["Ведёт сдачу: показания,", "платёж, документы"]),
        (530, "Наниматель", ["Сдаёт показания", "и отмечает платёж"]),
        (980, "Жилец-владелец", ["Ведёт квартиру,", "в которой живёт сам"]),
    ]
    for x, name, lines in people:
        parts.append(box(x, 100, 340, 100, "#d6eaf8", "#1b4f72", name, lines))

    parts.append(arrow(250, 200, 520, 348))
    parts.append(arrow(700, 200, 700, 348))
    parts.append(arrow(1150, 200, 880, 348))
    parts.append(label(250, 248, ["Открывает паспорт,", "подтверждает платёж"]))
    parts.append(label(700, 248, ["Сдаёт показания,", "прикладывает чек"]))
    parts.append(label(1150, 248, ["Ведёт паспорт", "без второй стороны"]))

    parts.append(
        '<rect x="160" y="300" width="1080" height="250" rx="12" fill="#f8fbfe" '
        'stroke="#1b4f72" stroke-width="2" stroke-dasharray="8 6"/>'
    )
    parts.append(
        text(
            180,
            326,
            "Граница ответственности команды: мобильное приложение и бэкенд Квартирника",
            14,
            "700",
            "#1b4f72",
            "start",
        )
    )
    parts.append(
        box(
            390,
            348,
            620,
            120,
            "#1b4f72",
            "#12344c",
            "Квартирник",
            ["Цифровой паспорт квартиры: техника, документы,", "показания, платежи и сроки"],
            title_fill="#ffffff",
            line_fill="#d4e6f1",
        )
    )
    parts.append(label(700, 500, ["Пользователь работает с системой по HTTPS через приложение"]))

    parts.append(arrow(500, 468, 210, 640))
    parts.append(arrow(620, 468, 510, 640))
    parts.append(arrow(780, 468, 810, 640))
    parts.append(arrow(900, 468, 1190, 640))
    parts.append(label(230, 575, ["Запрашивает", "доставку кода входа"]))
    parts.append(label(500, 575, ["Отправляет пуш", "на iOS"]))
    parts.append(label(860, 575, ["Отправляет пуш", "на Android"]))
    parts.append(label(1180, 575, ["Проверяет чек", "Premium"]))

    externals = [
        (70, "SMS-шлюз", ["Доставляет одноразовый", "код входа"]),
        (370, "APNs", ["Пуш на iOS", "в день срока"]),
        (670, "FCM", ["Пуш на Android", "в день срока"]),
        (970, "App Store / Google Play", ["Проверка чека", "подписки Premium"]),
    ]
    for x, name, lines in externals:
        parts.append(box(x, 640, 280, 100, "#ececec", "#666666", name, lines))

    parts.append(
        text(
            40,
            790,
            "Пользователь не подключается к базам, очереди и объектному хранилищу.",
            14,
            fill="#444444",
            anchor="start",
        )
    )
    parts.append(
        text(
            40,
            814,
            "Госуслуги, управляющие компании и перевод денег в границу системы не входят.",
            14,
            fill="#444444",
            anchor="start",
        )
    )
    parts.append("</svg>\n")
    return "\n  ".join(parts)


def container() -> str:
    w, h = 1760, 1360
    parts = [svg_header(w, h, "C4 Container — Квартирник")]
    parts.append(text(36, 40, "C4 Container · Квартирник", 28, "700", anchor="start"))
    parts.append(
        text(
            36,
            66,
            "Контейнеры для S1 (сдать показание) и S2 (подтвердить платёж). У каждого доменного сервиса своя Postgres.",
            15,
            fill="#444444",
            anchor="start",
        )
    )

    parts.append(
        box(
            680,
            88,
            400,
            86,
            "#d6eaf8",
            "#1b4f72",
            "Мобильное приложение",
            ["Expo, React Native · iOS и Android"],
        )
    )
    parts.append(arrow(880, 174, 880, 214))
    parts.append(label(1088, 196, ["HTTPS / JSON, JWT, Idempotency-Key · S1, S2"]))

    parts.append(
        box(
            620,
            214,
            520,
            86,
            "#1b4f72",
            "#12344c",
            "api-gateway",
            ["Go · единственный HTTPS-вход, проверка JWT, своей базы нет"],
            title_fill="#ffffff",
            line_fill="#d4e6f1",
        )
    )

    services = [
        (40, "identity", ["Go · вход и сессии"], "Postgres identity", ["пользователи, сессии,", "устройства"]),
        (320, "membership", ["Go · стороны и Authorize"], "Postgres membership", ["стороны, участия,", "приглашения"]),
        (600, "metering", ["Go · счётчики и показания"], "Postgres metering", ["показания месяца,", "outbox"]),
        (880, "payments", ["Go · отметка платежа"], "Postgres payments", ["платёж месяца,", "outbox"]),
        (1160, "calendar", ["Go · задачи месяца"], "Postgres calendar", ["задачи показаний", "и платежа, inbox"]),
        (1440, "media", ["Go · файлы и проверка байтов"], "Postgres media", ["объекты, резервы,", "статусы"]),
    ]

    parts.append(arrow(880, 300, 880, 348))
    parts.append(label(880, 328, ["gRPC к домену маршрута · S1, S2"]))
    parts.append(
        '<line x1="170" y1="348" x2="1570" y2="348" stroke="#1b4f72" stroke-width="2"/>'
    )
    for x, *_ in services:
        parts.append(arrow(x + 130, 348, x + 130, 372))

    for x, name, tech, db, data in services:
        parts.append(box(x, 372, 260, 80, "#d4e6f1", "#1b4f72", name, tech))
        parts.append(arrow(x + 130, 452, x + 130, 484))
        parts.append(label(x + 168, 472, ["SQL"]))
        parts.append(box(x, 484, 260, 80, "#fdebd0", "#b9770e", db, data))

    parts.append(box(200, 590, 360, 80, "#e8daef", "#6c3483", "NATS JetStream", ["3 узла · факты между доменами"]))
    parts.append(box(700, 590, 320, 80, "#e8daef", "#6c3483", "S3", ["приватный бакет · фото и чеки"]))
    parts.append(box(1160, 590, 320, 80, "#ececec", "#666666", "SMS-шлюз", ["внешняя система · код входа"]))

    parts.append(text(36, 710, "Связи между контейнерами", 18, "700", anchor="start"))

    rows = [
        (630, "metering → membership", "gRPC Authorize: кто сдаёт показание", "S1"),
        (678, "payments → membership", "gRPC Authorize: кто подтверждает платёж", "S2"),
        (726, "media → membership", "gRPC Authorize на каждое скачивание файла", "S1"),
        (774, "metering → media", "gRPC резерв объекта фото", "S1"),
        (822, "payments → media", "gRPC резерв чека, если файл приложен", "S2"),
        (870, "metering → NATS JetStream", "событие reading.committed после коммита", "S1"),
        (918, "payments → NATS JetStream", "событие payment.settled после коммита", "S2"),
        (966, "NATS JetStream → calendar", "inbox закрывает задачу месяца", "S1, S2"),
        (1014, "media → S3", "S3 API: запись и чтение байтов", "S1"),
        (1062, "Мобильное приложение → S3", "HTTPS PUT байтов по presigned URL", "S1"),
        (1110, "identity → SMS-шлюз", "HTTPS: доставка одноразового кода входа", "вход"),
    ]
    parts.append(
        '<rect x="36" y="726" width="1688" height="530" rx="8" fill="#f8fbfe" stroke="#1b4f72" stroke-width="1.5"/>'
    )
    parts.append(text(56, 752, "Источник", 13, "700", "#1b4f72", "start"))
    parts.append(text(430, 752, "Получатель и назначение", 13, "700", "#1b4f72", "start"))
    parts.append(text(1280, 752, "Протокол / формат", 13, "700", "#1b4f72", "start"))
    parts.append(text(1600, 752, "Сценарий", 13, "700", "#1b4f72", "start"))

    details = [
        ("metering", "membership · проверка права сдать показание", "gRPC", "S1"),
        ("payments", "membership · проверка права подтвердить платёж", "gRPC", "S2"),
        ("media", "membership · повторная проверка права на файл", "gRPC", "S1"),
        ("metering", "media · резерв объекта фото", "gRPC", "S1"),
        ("payments", "media · резерв чека, если файл приложен", "gRPC", "S2"),
        ("metering", "NATS JetStream · reading.committed", "событие после коммита", "S1"),
        ("payments", "NATS JetStream · payment.settled", "событие после коммита", "S2"),
        ("NATS JetStream", "calendar · закрыть задачу месяца", "inbox / событие", "S1, S2"),
        ("media", "S3 · запись и чтение байтов", "S3 API", "S1"),
        ("Мобильное приложение", "S3 · загрузка фото показания", "HTTPS PUT, presigned URL", "S1"),
        ("identity", "SMS-шлюз · доставка кода входа", "HTTPS", "вход"),
        ("api-gateway", "identity, membership, metering, payments, calendar, media", "gRPC", "S1, S2"),
    ]
    y = 778
    for src, dest, proto, scenario in details:
        parts.append(text(56, y, src, 14, "400", "#1b1b1b", "start"))
        parts.append(text(430, y, dest, 14, "400", "#1b1b1b", "start"))
        parts.append(text(1280, y, proto, 14, "400", "#1b1b1b", "start"))
        parts.append(text(1600, y, scenario, 14, "400", "#1b1b1b", "start"))
        y += 36

    parts.append(
        text(
            36,
            1288,
            "Сплошной вызов ждёт ответа. Событие уходит после коммита Postgres источника. Клиент не ходит в доменные сервисы, базы и JetStream.",
            14,
            fill="#444444",
            anchor="start",
        )
    )
    parts.append(
        text(
            36,
            1312,
            "Домены passport, documents, billing, history, notification и content на схеме не показаны: выбранные сценарии их не требуют.",
            14,
            fill="#444444",
            anchor="start",
        )
    )
    parts.append("</svg>\n")
    return "\n  ".join(parts)


def main() -> None:
    (OUT / "c4-context.svg").write_text(context(), encoding="utf-8")
    (OUT / "c4-container.svg").write_text(container(), encoding="utf-8")


if __name__ == "__main__":
    main()
