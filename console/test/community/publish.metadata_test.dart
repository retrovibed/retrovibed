import 'dart:async';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/community/publish.item.dart';
import 'package:retrovibed/community/publish.metadata.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/inputs/temporal/instance.dart' as temporal;
import 'package:retrovibed/library/api.dart';
import 'package:retrovibed/library/api.scope.dart';
import 'package:retrovibed/media.dart' as apimedia;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

const _nonNilUuid = '12345678-1234-1234-1234-123456789012';

PublishItem _item({
  String id = 'library-id',
  String description = 'Test Content',
  String knownMediaId = '',
  String torrentId = '',
}) => PublishItem(
  Media(
    id: id,
    description: description,
    mimetype: 'video/mp4',
    knownMediaId: knownMediaId,
    torrentId: torrentId,
  ),
);

Future<KnownCreateResponse> _created(KnownCreateRequest req) =>
    Future.value(KnownCreateResponse(known: req.known.deepCopy()..uid = _nonNilUuid));

Widget _build(
  List<PublishItem> items, {
  VoidCallback? onConfirm,
  void Function(PublishItem)? onRemove,
  Future<KnownLookupResponse> Function(String)? get,
  Future<KnownCreateResponse> Function(KnownCreateRequest)? create,
  void Function(String, Media)? discovered,
  void Function(String, Media)? library,
}) => ScopeLibrary.fake(
  apimedia.ScopeMedia.fake(
    PublishMetadata(items: items, onRemove: onRemove ?? (_) {}, onConfirm: onConfirm ?? () {}),
    media: apimedia.APIMedia.fake(
      metadatasync: (id, m, {options = const []}) {
        library?.call(id, m);
        return Future.value(MediaUpdateResponse(media: m));
      },
    ),
    discovered: apimedia.APIDiscovered.fake(
      metadatasync: (id, m, {options = const []}) {
        discovered?.call(id, m);
        return Future.value(MetadataSyncResponse());
      },
    ),
  ),
  known: APIKnown.fake(
    get: (id, {host, options = const []}) =>
        get?.call(id) ??
        Future.value(
          KnownLookupResponse(
            known: Known(uid: id, description: 'Existing'),
          ),
        ),
    create: (req, {options = const []}) => (create ?? _created)(req),
  ),
);

Future<void> _submit(WidgetTester tester) async {
  await tester.tap(find.text('Continue'));
  await tester.pumpAndSettle();
}

void main() {
  group('PublishMetadata', () {
    testWidgets('expanding an item renders its form', (tester) async {
      await tester.pumpApp(_build([_item(description: 'My Movie')]));
      await tester.pumpAndSettle();
      expect(find.text('Title'), findsNothing);

      await tester.tap(find.text('My Movie'));
      await tester.pumpAndSettle();

      expect(find.widgetWithText(TextFormField, 'My Movie'), findsOneWidget);
      expect(find.text('Summary'), findsOneWidget);
      expect(find.text('Image URL (optional)'), findsOneWidget);
      expect(find.text('Release Date'), findsOneWidget);
      expect(find.text('Adult content'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('loads existing metadata when knownMediaId is set', (tester) async {
      final requested = <String>[];

      await tester.pumpApp(
        _build(
          [_item(knownMediaId: _nonNilUuid), _item(id: 'new', description: 'New')],
          get: (id) {
            requested.add(id);
            return Future.value(
              KnownLookupResponse(
                known: Known(uid: id, description: 'Loaded Title'),
              ),
            );
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(requested, equals([_nonNilUuid]));
      expect(find.text('Loaded Title'), findsOneWidget);
      expect(find.text('New'), findsOneWidget);
    });

    testWidgets('metadata that no longer exists starts from the defaults', (tester) async {
      await tester.pumpApp(
        _build([_item(knownMediaId: _nonNilUuid)], get: (_) => Future.error(http.Response('', 404))),
      );
      await tester.pumpAndSettle();

      expect(find.text('Test Content'), findsOneWidget);
      expect(tester.widget<ElevatedButton>(find.byType(ElevatedButton)).onPressed, isNotNull);
    });

    testWidgets('a failed lookup blocks continuing', (tester) async {
      final item = _item(knownMediaId: _nonNilUuid);
      await tester.pumpApp(_build([item], get: (_) => Future.error(http.Response('', 400))));
      await tester.pumpAndSettle();

      expect(item.loaded, isFalse);
      expect(item.cause, isNot(ds.Cause.zero));
      expect(tester.widget<ElevatedButton>(find.byType(ElevatedButton)).onPressed, isNull);
    });

    testWidgets('a lookup abandoned by leaving is requested again', (tester) async {
      final item = _item(knownMediaId: _nonNilUuid);
      final pending = Completer<KnownLookupResponse>();
      await tester.pumpApp(_build([item], get: (_) => pending.future));
      await tester.pump();
      await tester.pumpWidget(const SizedBox());
      pending.complete(KnownLookupResponse(known: Known(description: 'Late')));
      await tester.pump();
      expect(item.loaded, isFalse);

      await tester.pumpApp(_build([item]));
      await tester.pumpAndSettle();

      expect(find.text('Existing'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('submit with an empty title expands the item and does not continue', (tester) async {
      var confirmed = false;
      final created = <String>[];

      await tester.pumpApp(
        _build(
          [_item(), _item(id: 'untitled', description: '')],
          onConfirm: () => confirmed = true,
          create: (req) {
            created.add(req.known.id);
            return _created(req);
          },
        ),
      );
      await tester.pumpAndSettle();
      await _submit(tester);

      expect(confirmed, isFalse);
      expect(created, isEmpty);
      expect(find.text('a title is required'), findsOneWidget);
      expect(find.text('Title'), findsOneWidget, reason: 'only the invalid item is expanded');
      expect(tester.takeException(), isNull);
    });

    testWidgets('submit creates metadata identified by the content and links it', (tester) async {
      var confirmed = 0;
      final created = <String>[];
      final torrents = <(String, String)>[];
      final library = <(String, String)>[];

      await tester.pumpApp(
        _build(
          [_item(id: 'a', torrentId: _nonNilUuid), _item(id: 'b')],
          onConfirm: () => confirmed++,
          create: (req) {
            created.add(req.known.id);
            return _created(req);
          },
          discovered: (id, m) => torrents.add((id, m.knownMediaId)),
          library: (id, m) => library.add((id, m.knownMediaId)),
        ),
      );
      await tester.pumpAndSettle();
      await _submit(tester);

      expect(created, equals(['a', 'b']));
      expect(torrents, equals([(_nonNilUuid, _nonNilUuid)]), reason: 'only items with a torrent');
      expect(library, equals([('a', _nonNilUuid), ('b', _nonNilUuid)]));
      expect(confirmed, equals(1));

      await _submit(tester);
      expect(created, equals(['a', 'b']), reason: 'saved items are not saved again');
      expect(confirmed, equals(2));
      expect(tester.takeException(), isNull);
    });

    testWidgets('existing metadata is only saved when edited', (tester) async {
      final created = <Known>[];
      var confirmed = 0;

      await tester.pumpApp(
        _build(
          [_item(knownMediaId: _nonNilUuid)],
          onConfirm: () => confirmed++,
          create: (req) {
            created.add(req.known.deepCopy());
            return _created(req);
          },
        ),
      );
      await tester.pumpAndSettle();
      await _submit(tester);
      expect(created, isEmpty);
      expect(confirmed, equals(1));

      await tester.tap(find.text('Existing'));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).first, 'Edited');
      await tester.pumpAndSettle();
      await _submit(tester);

      expect(created.map((k) => (k.id, k.description)), equals([('library-id', 'Edited')]));
      expect(confirmed, equals(2));
      expect(tester.takeException(), isNull);
    });

    testWidgets('the release date is sent as an RFC3339 UTC timestamp', (tester) async {
      final released = <String>[];
      final date = DateTime(2020, 3, 4, 12);

      await tester.pumpApp(
        _build(
          [_item()],
          create: (req) {
            released.add(req.known.released);
            return _created(req);
          },
        ),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('Test Content'));
      await tester.pumpAndSettle();
      tester.widget<temporal.Instance>(find.byType(temporal.Instance)).onChanged(date.toUtc());
      await tester.pumpAndSettle();
      await _submit(tester);

      expect(released.single, endsWith('Z'));
      expect(DateTime.parse(released.single).isAtSameMomentAs(date), isTrue);
    });

    testWidgets('an item that fails to save does not stop the others', (tester) async {
      var confirmed = false;
      var fail = true;
      final items = [_item(id: 'a'), _item(id: 'b')];

      await tester.pumpApp(
        _build(
          items,
          onConfirm: () => confirmed = true,
          create: (req) => fail && req.known.id == 'a' ? Future.error(http.Response('', 400)) : _created(req),
        ),
      );
      await tester.pumpAndSettle();
      await _submit(tester);

      expect(items.map((i) => i.saved), equals([false, true]));
      expect(items.first.cause, isNot(ds.Cause.zero));
      expect(confirmed, isFalse);

      fail = false;
      await _submit(tester);
      expect(confirmed, isTrue);
      expect(tester.takeException(), isNull);
    });

    testWidgets('remove button reports the item', (tester) async {
      final item = _item();
      PublishItem? removed;
      await tester.pumpApp(_build([item], onRemove: (i) => removed = i));
      await tester.pumpAndSettle();

      await tester.tap(find.byTooltip('remove'));
      expect(removed, same(item));
    });

    testWidgets('renders without overflow', (tester) async {
      final entry = _resolutions.currentValue!;

      // without a title the form is expanded once submitted.
      await tester.pumpApp(
        physicalSize: entry.value,
        _build([_item(), _item(id: 'b', description: '')]),
      );
      await tester.pumpAndSettle();
      await _submit(tester);

      expect(find.text('Title'), findsOneWidget);
      expect(tester.takeException(), isNull);
    }, variant: _resolutions);
  });
}
