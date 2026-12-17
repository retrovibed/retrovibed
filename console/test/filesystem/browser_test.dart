import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/filesystem.dart' as filesystem;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _photos = uuidx.withSuffix(1);
final _nested = uuidx.withSuffix(2);

media.Media _directory(String id, String description, {String parent = ""}) => media.Media(
  id: id,
  description: description,
  mimetype: mimex.directory,
  createdAt: '2026-01-01T00:00:00Z',
  archiveId: uuidx.min(),
  torrentId: uuidx.min(),
  knownMediaId: uuidx.min(),
  directoryId: parent.isEmpty ? uuidx.min() : parent,
);

media.Media _file(String id, String description, {String parent = ""}) => media.Media(
  id: id,
  description: description,
  mimetype: 'audio/mp3',
  createdAt: '2026-01-01T00:00:00Z',
  archiveId: uuidx.min(),
  torrentId: uuidx.min(),
  knownMediaId: uuidx.min(),
  directoryId: parent.isEmpty ? uuidx.min() : parent,
);

// records what the browser asked for so navigation can be asserted on the request rather
// than on rendering alone.
class _Searches {
  final List<String> directories = [];

  Future<filesystem.FilesystemSearchResponse> call(
    filesystem.FilesystemSearchRequest req, {
    String? host,
    List<httpx.Option> options = const [],
  }) async {
    directories.add(req.directoryId);

    if (req.directoryId == _photos) {
      return filesystem.FilesystemSearchResponse(
        next: req,
        items: [
          _directory(_nested, "2026", parent: _photos),
          _file(uuidx.withSuffix(3), "take.five.mp3", parent: _photos),
        ],
        breadcrumb: [_directory(_photos, "photos")],
      );
    }

    return filesystem.FilesystemSearchResponse(
      next: req,
      items: [_directory(_photos, "photos"), _file(uuidx.withSuffix(4), "loose.mp3")],
      breadcrumb: [],
    );
  }
}

Widget _harness(_Searches searches) => filesystem.ScopeFilesystem.fake(
  filesystem.Browser(
    search: ValueNotifier(media.MediaSearchState(next: media.MediaSearchRequest())),
    mode: ValueNotifier(media.SearchMode.filesystem),
    onModeChanged: (_) {},
  ),
  filesystem: filesystem.APIFilesystem.fake(search: searches.call),
);

void main() {
  testWidgets('lists the root and shows no parent entry there', (WidgetTester tester) async {
    final searches = _Searches();
    await tester.pumpApp(_harness(searches));
    await tester.pumpAndSettle();

    expect(searches.directories, [uuidx.min()]);
    expect(find.text('photos'), findsOneWidget);
    expect(find.text('loose.mp3'), findsOneWidget);

    // the root has nowhere to go up to.
    expect(find.text('..'), findsNothing);
  });

  testWidgets('opening a directory lists it and offers a parent entry', (WidgetTester tester) async {
    final searches = _Searches();
    await tester.pumpApp(_harness(searches));
    await tester.pumpAndSettle();

    await tester.tap(find.text('photos'));
    await tester.pumpAndSettle();

    expect(searches.directories, [uuidx.min(), _photos]);
    expect(find.text('2026'), findsOneWidget);
    expect(find.text('take.five.mp3'), findsOneWidget);
    expect(find.text('..'), findsOneWidget);
    expect(find.text('loose.mp3'), findsNothing);
  });

  testWidgets('the parent entry returns to the containing directory', (WidgetTester tester) async {
    final searches = _Searches();
    await tester.pumpApp(_harness(searches));
    await tester.pumpAndSettle();

    await tester.tap(find.text('photos'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('..'));
    await tester.pumpAndSettle();

    // a single ancestor means the parent is the root.
    expect(searches.directories, [uuidx.min(), _photos, uuidx.min()]);
    expect(find.text('loose.mp3'), findsOneWidget);
  });

  testWidgets('the info button toggles a file\'s details', (WidgetTester tester) async {
    final searches = _Searches();
    await tester.pumpApp(_harness(searches));
    await tester.pumpAndSettle();

    expect(find.text('audio/mp3'), findsNothing);

    // rows render in listing order: photos, then loose.mp3.
    await tester.tap(find.byIcon(Icons.info_outline).last);
    await tester.pumpAndSettle();

    expect(find.text('audio/mp3'), findsOneWidget);
    expect(find.byIcon(Icons.download), findsOneWidget);
    expect(find.text('created'), findsOneWidget);
    expect(find.text('updated'), findsOneWidget);

    await tester.tap(find.byIcon(Icons.info_outline).last);
    await tester.pumpAndSettle();

    expect(find.text('audio/mp3'), findsNothing);
  });

  testWidgets('a directory\'s details carry only its type and actions', (WidgetTester tester) async {
    final searches = _Searches();
    await tester.pumpApp(_harness(searches));
    await tester.pumpAndSettle();

    await tester.tap(find.byIcon(Icons.info_outline).first);
    await tester.pumpAndSettle();

    expect(find.text(mimex.directory), findsOneWidget);
    expect(find.byIcon(Icons.delete), findsOneWidget);
    expect(find.byIcon(Icons.download), findsNothing);
    expect(find.text('created'), findsNothing);
    expect(find.text('updated'), findsNothing);

    // opening details does not navigate into the directory.
    expect(searches.directories, [uuidx.min()]);
  });

  testWidgets('the path appears in the search hint', (WidgetTester tester) async {
    final searches = _Searches();
    await tester.pumpApp(_harness(searches));
    await tester.pumpAndSettle();

    expect(find.text('search the library'), findsOneWidget);

    await tester.tap(find.text('photos'));
    await tester.pumpAndSettle();

    expect(find.text('search in photos'), findsOneWidget);
  });

  testWidgets('monitored directories cover the browser until closed', (WidgetTester tester) async {
    final searches = _Searches();
    await tester.pumpApp(_harness(searches));
    await tester.pumpAndSettle();

    await tester.tap(find.text('photos'));
    await tester.pumpAndSettle();

    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Automatic Archival'));
    await tester.pumpAndSettle();

    expect(find.byType(filesystem.AutoimportSearch), findsOneWidget);
    expect(find.text('search monitored directories'), findsOneWidget);

    // the close button sits in the tray, outside the local authorization cache, so it remains
    // usable even though the local daemon is unreachable in tests.
    await tester.tap(find.byIcon(Icons.close));
    await tester.pumpAndSettle();

    // closing returns to the directory that was open, without refetching it.
    expect(find.byType(filesystem.AutoimportSearch), findsNothing);
    expect(find.text('take.five.mp3'), findsOneWidget);
    expect(searches.directories, [uuidx.min(), _photos]);
  });
}
