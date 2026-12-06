# Pinball Fantasies Native

[English](README.md) | **Русский**

Нативная beta-реконструкция DOS-версии **Pinball Fantasies** для современных Windows, Linux, macOS и Android.

> **Важно:** публичные сборки содержат только официальную 10-минутную демоверсию Party Land. Для полной игры нужна собственная легально полученная DOS-версия.

## Быстрый старт

Скачайте актуальный [релиз v0.1.8](https://github.com/voobrazimoe/pinball-fantasies-native/releases/tag/v0.1.8) для своей платформы:

- [Windows x86_64: pinballfantasies.exe](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.1.8/pinballfantasies.exe)
- [Linux x86_64: PinballFantasies-x86_64.AppImage](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.1.8/PinballFantasies-x86_64.AppImage)
- [macOS Apple Silicon ARM64: PinballFantasies-arm64.zip](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.1.8/PinballFantasies-arm64.zip)
- [macOS Intel x86_64: PinballFantasies-x86_64.zip](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.1.8/PinballFantasies-x86_64.zip)
- [Android ARM64 + x86_64: PinballFantasies-android.apk](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.1.8/PinballFantasies-android.apk)
- [Контрольные суммы SHA256](https://github.com/voobrazimoe/pinball-fantasies-native/releases/download/v0.1.8/SHA256SUMS.txt)

## Что нового в v0.1.8

- **Геймпады на всех платформах:** SDL2 GameController на Linux/Steam Deck, XInput на Windows, Apple GameController на macOS и ввод с контроллеров на Android. Плечевые кнопки и триггеры управляют флипперами, X — пружиной запуска, Y — толчком, Start — паузой. Контекстные подсказки отображаются поверх игрового кадра.
- **Контроллеры PlayStation на Windows:** DualSense, DualSense Edge и DualShock 4 работают напрямую по USB или Bluetooth, без Steam и DS4Windows.
- **Плавность на Windows:** вывод кадров синхронизирован с вертикальной развёрткой монитора. Переменная окружения `PF12_VSYNC` принимает значения `vblank` (по умолчанию), `dwm` или `off`.
- **Исправление на Android:** убрана лишняя янтарная полоска рядом с кнопкой Pull при натяжении пружины.

Правила и физика игры не изменились. Подробнее — в [описании релиза v0.1.8](https://github.com/voobrazimoe/pinball-fantasies-native/releases/tag/v0.1.8) и [инструкции по геймпадам и Steam Deck](docs/gamepads-steam-deck.md).

Пока полная игра не установлена, при запуске любая сборка предлагает выбор: **импортировать полную игру** из папки с оригинальной DOS-версией или **запустить встроенную 10-минутную демоверсию**. Импортированные файлы проверяются и копируются в собственное хранилище приложения; после импорта полной игры выбор больше не появляется.

Для macOS 13 и новее скачайте ZIP для своего Mac, распакуйте его и запустите приложение. Нажмите **Import Full Game…** и выберите каталог оригинальной DOS-игры; файлы проверяются и копируются в Application Support. Публичные Mac-сборки имеют ad-hoc подпись и не прошли нотариализацию. Подробнее — в [инструкции по сборке и использованию macOS-версии](docs/macos.md).

На Windows/Linux кнопка **Import game…** копирует выбранную папку в `userdata/Data` рядом с исполняемым файлом (на Linux используется системный диалог `zenity` или `kdialog`). Оригинальные DOS-данные можно также положить рядом с исполняемым файлом либо указать каталог явно; тогда выбор не показывается:

```text
pinballfantasies.exe -data-dir "D:\Games\Pinball Fantasies"
```

```sh
chmod +x PinballFantasies-x86_64.AppImage
./PinballFantasies-x86_64.AppImage -data-dir "/path/to/Pinball Fantasies"
```

## Быстрый старт на Android

Скачайте публичный `PinballFantasies-android.apk` из релиза v0.1.8 по ссылке выше:

1. Установите APK и откройте Pinball Fantasies (Android 8.1 или новее).
2. Нажмите **Import DOS folder** и выберите папку с поддерживаемыми оригинальными DOS-файлами из списка ниже либо нажмите **Play 10-minute demo**.
3. Приложение проверит и скопирует 11 обязательных PRG/MOD-файлов и необязательный `PINBALL.CFG` в приватное хранилище; исходные файлы останутся неизменными.
4. Выберите стол через контекстные сенсорные элементы либо подключите физическую клавиатуру. При внешней клавиатуре сенсорные панели автоматически скрываются.

Кроме 10-минутной демоверсии, файлы игры не включены. Универсальный APK содержит
arm64-v8a и x86_64, подписан ключом разработки и поддерживает страницы памяти 16 КБ. Если прежний APK подписан другим ключом, перед установкой этого релиза удалите старую версию, а затем повторно импортируйте папку DOS-игры.
Подробнее: [Android](docs/android.md), [управление с геймпада](docs/gamepads-steam-deck.md).

Поддерживаются четыре DOS-установки: исходный розничный выпуск, набор Power Pack
`21STCENT/FANTASY` и оба набора Deluxe CD `PFD/FANTASY` (включая копию GOG).
Укажите папку с файлами игры, вариант определяется автоматически. Подробнее:
[данные игры](docs/runtime-data.md).

Для запуска используются 11 файлов PRG/MOD из поддерживаемой DOS-установки:

```text
INTRO.PRG  INTRO.MOD  MOD2.MOD
TABLE1.PRG TABLE1.MOD
TABLE2.PRG TABLE2.MOD
TABLE3.PRG TABLE3.MOD
TABLE4.PRG TABLE4.MOD
```

Официальная **10-минутная DOS-демоверсия Party Land** входит в каждую сборку:
интро демоверсии, выбор стола (играть можно только на Party Land), настройки и
финальный текст; игра завершается по истечении таймера демо. Папку только с
`INTRO.PRG`, `INTRO.MOD`, `MOD2.MOD`, `TABLE1.PRG` и `TABLE1.MOD` демоверсии
можно также указать через `-data-dir`. Что доказано, а что идёт по правилам полной
игры — в [заметках о демо](docs/partyland-10min-demo.md).

`PINBALL.CFG` — необязательный импорт старых настроек. Отсутствующий или некорректный CFG заменяется встроенными настройками; PFNC хранится отдельно в пользовательском состоянии. Совместимость проверяется по реально используемым данным; точные хеши целых файлов нужны только для эталонных проверок.

Оригиналы используются только для чтения. На Windows/Linux нативные настройки, рекорды и логи записываются в `userdata/` рядом с EXE/AppImage; если туда нельзя писать, используется пользовательский каталог конфигурации. macOS импортирует оригиналы в `~/Library/Application Support/PinballFantasies/Data/`, а настройки и рекорды записывает в соседний каталог `State/`, вне приложения.

Необязательные `TABLE*.HI` на всех платформах служат исходными рекордами только для чтения; импортёры macOS и Android копируют их вместе с полной игрой. Без них берутся встроенные заводские значения.

## Что реализовано

Работают все четыре стола:

- Party Land
- Speed Devils
- Billion Dollar Gameshow
- Stones ’N Bones

Порт включает нативные правила и машины состояний столов, целочисленную физику шара, флипперы, пружину, толчки и tilt, матричное табло, лампы и анимированные элементы поля, рекорды, настройки, tracker/module-музыку и эффекты, изменяемые по размеру окна, платформенный fullscreen и отдельные нативные backend'ы для Windows/Linux/macOS. Windows использует Win32/GDI/waveOut, Linux — SDL2, macOS — AppKit/Core Animation/AudioUnit вокруг общего Go-движка и C ABI.

Это не DOSBox, не интерпретатор x86 и не оболочка вокруг оригинального EXE. Оригинальные файлы читаются как данные; их x86-код не выполняется.

## Управление и мультиплеер

До загрузки стола:

| Клавиша | Действие |
|---|---|
| `F1`–`F4` | Party Land / Speed Devils / Billion Dollar Gameshow / Stones ’N Bones |
| `F5` | Настройки |

После загрузки стола:

| Клавиша | Действие |
|---|---|
| `F1`–`F8` | Начать игру на 1–8 игроков |
| `Enter` | Добавить игрока до запуска первого шара |
| `Down Arrow` | Удерживать для натяжения пружины, отпустить для запуска |
| Левые/правые `Shift`, `Ctrl`, `Alt` (`Option` на macOS) | Соответствующие левый/правый флипперы |
| `Space` | Толчок стола; повторные толчки могут вызвать tilt |
| `P` | Пауза |
| `M` | Включить/выключить музыку |
| `Alt+Enter` (Windows/Linux) | Borderless fullscreen |
| `Option+Return`, `Command+F` или View → Toggle Full Screen (macOS) | Нативный fullscreen |
| `Esc` | Назад / выход в зависимости от экрана |

На macOS `Z` / `/` и стрелки влево / вправо — дополнительные клавиши левого/правого флиппера. Если Mac сообщает стороны Shift наоборот, включите **View → Swap Left/Right Shift**. Настройка сохраняется после перезапуска и влияет только на Shift.

До первого запуска `F1`–`F8` меняют количество игроков, а `Enter` добавляет игрока до восьми. После первого запуска количество фиксируется на всю игру. Игроки чередуются по раундам шаров; extra ball остаётся у того, кто его заработал. У каждого игрока собственные очки и сохраняемое состояние стола. При переходе к следующему игроку матрица сразу показывает его счёт и номер шара, ещё до запуска.

После игры на восемь игроков оригинальное поведение attract mode игнорирует `Enter`; следующую игру нужно начинать через `F1`–`F8`.

Геймпады подключены через SDL2 на Linux, XInput и нативный HID для DualSense/DualShock 4 на Windows, GameController на macOS
и события игровых устройств Android: плечевые кнопки и триггеры управляют
флипперами, X заряжает и отпускает пружину, Y выполняет толчок, Start ставит игру
на паузу. Управление меню, две раскладки Steam Input и оставшиеся проверки на
устройстве описаны в [инструкции для геймпадов и Steam Deck](docs/gamepads-steam-deck.md).

## Настройки и режим полного стола

В настройках F5 доступны профили `CRT: OFF`, `LOTTES FAST`, `HYLLIAN` и `PI LITE`. На Android тот же пункт находится в меню **Options**. Эффект виден сразу, а выбор сохраняется между запусками. Профили сохраняют пропорции кадра и смягчают линии развёртки при небольшом размере окна.

Lottes Fast использует косинусный профиль луча и гауссово сглаживание по горизонтали. Hyllian использует более резкую кубическую интерполяцию и расширяет луч на светлых участках. Pi Lite — лёгкий профиль в духе CRT-Pi. См. [Lottes Fast](https://github.com/libretro/glsl-shaders/blob/master/crt/shaders/crt-lottes-fast.glsl), [CRT-Hyllian](https://github.com/libretro/glsl-shaders/blob/master/crt/shaders/hyllian/crt-hyllian.glsl) и [CRT-Pi](https://github.com/libretro/glsl-shaders/blob/master/crt/shaders/crt-pi.glsl).

На Windows, Linux и macOS игра открывается в последнем выбранном режиме окна. Чтобы выйти из полноэкранного режима, нажмите ту же комбинацию клавиш.

`SCROLLING: OFF` — нативное расширение. Оно показывает целиком игровое поле 320×576 вместе с матрицей 320×33, итоговый логический кадр — 320×609. Физика и правила остаются теми же, что и в режимах с прокруткой.

## Звук

Нативный mixer воспроизводит исходную четырёхканальную tracker/module-музыку и эффекты как 48 кГц signed 16-bit stereo. Каналы 0 и 3 направлены влево, 1 и 2 — вправо, по аппаратной схеме Amiga Paula.

## Сборка и проверки

См. [инструкцию по сборке](docs/build.md). Публичный CI выполняет общие asset-free тесты и нативные проверки Windows/Linux, а также тесты и сборку Mac-хоста ARM64 с Apple SDK и кросс-сборку Intel x86_64. Коммерческие игровые данные и исторические исходники не скачиваются. Hosted asset-free проверки отделены от локальной проверки с оригиналами. macOS replay-проверки с оригиналами и нативные сценарии прошли; приёмка игры и управления на физическом Mac записана в [отчёте](docs/macos-validation.md).

Полезная документация:

- [Сборка и использование macOS-версии](docs/macos.md)
- [Проверки macOS-версии](docs/macos-validation.md)
- [Архитектура](docs/architecture.md)
- [Граница runtime-данных](docs/runtime-data.md)
- [Происхождение и границы лицензии](docs/provenance.md)

Сохранённый детерминированный oracle Party Land: 1200 ticks, счёт `000002300000`, ball 2, frame SHA256 `f9b5160b3173c35f2798dd5e270e7ded40c33642605e21c0935cd083ff231a5e`.

## Ограничения beta

На некоторых Linux-системах с несколькими мониторами вход/выход из fullscreen может на мгновение вызвать flicker или перемещение окна между дисплеями.

Для Windows используется нативный backend Win32/GDI/waveOut. Hosted Windows build/tests и документированные Wine/live-регрессии проходят, но этот beta-релиз не заявляет исчерпывающую проверку всех сочетаний multiplayer/fullscreen/audio на физическом Windows-компьютере.

## Локальный self-contained builder

Для личного использования на Windows/Linux `./tools/build_personal_release.sh "/path/to/original/game"` создаёт self-contained сборки в `release/personal/` из тех же 11 игровых файлов и необязательного файла настроек. Эти сборки содержат ваши коммерческие игровые данные и **не являются распространяемыми релизами проекта**. Их нельзя коммитить, пушить или загружать в Releases.

Для macOS команда `python3 tools/build_personal_macos.py "/path/to/original/game"` создаёт отдельные приложения ARM64 и x86_64 с автоматическим импортом при первом запуске. На них распространяется та же граница локального использования коммерческих данных.

## Лицензия и игровые данные

Нативный код и материалы, созданные для этого проекта, распространяются по [MIT License](LICENSE), copyright (c) 2026 voobrazimoe.

Сам Pinball Fantasies не перелицензируется. Оригинальные коммерческие игровые данные, графика, музыка и исторические/reference-исходники не покрываются MIT. Проект не заявляет права собственности на торговые марки, графику, музыку или коммерческие данные оригинальной игры.

Подробнее: [происхождение и границы проекта](docs/provenance.md).
