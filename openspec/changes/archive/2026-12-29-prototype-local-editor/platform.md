# Bouw en installatie

Alle vijf doelen bouwen met Go en CGO uitgeschakeld. De buildmachine heeft geen grafische SDK nodig. De CLI heeft op Linux nu wel de glibc-loader, libc, libdl en libpthread nodig door purego. Controleer daarom de uitvoerbare bestanden op glibc-systemen en ga niet uit van een statisch gelinkte Linux-binary.

Alleen voor het editorvenster zijn een desktop en de systeemcomponent nodig. Windows gebruikt WebView2, macOS de systeemframeworks AppKit en WebKit, Linux GTK 3 met WebKitGTK 4.1 vanaf 2.40. De editor installeert niets. De PDF-knop gebruikt de bestaande optionele Chromium-installatie.
