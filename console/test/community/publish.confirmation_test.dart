import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/community.dart';
import 'package:retrovibed/community/community.detail.dart';
import 'package:retrovibed/community/publish.confirmation.dart';
import 'package:retrovibed/community/publish.item.dart';
import 'package:retrovibed/media/media.pb.dart';
import 'package:retrovibed/media/media.known.pb.dart';
import 'package:retrovibed/timex.dart' as timex;
import 'package:retrovibed/uuidx.dart' as uuidx;

final _resolutions = Resolutions.variant();

const _communityId = 'comm-id-123';
const _interval = Duration(seconds: 1);

PublishItem _item({String id = 'a', String description = 'My Video', String mimetype = 'video/mp4'}) =>
    PublishItem(Media(id: id, description: description, mimetype: mimetype))
      ..known = Known(uid: 'known-$id', description: description);

// a daemon which has accepted what is published to it, content is uploading until removed.
class _Daemon {
  final List<PublishContentRequest> requests = [];
  final Set<String> uploading = {};
  final Set<String> failed = {};
  // library ids which are refused.
  final Set<String> refused = {};
  // content which was uploading before any of ours.
  final List<PublishedContent> backlog = [];
  bool unavailable = false;
  int searches = 0;

  static String published(String libraryId) => 'published-$libraryId';

  Future<PublishContentResponse> publish(String cid, PublishContentRequest req) {
    requests.add(req);
    final id = req.publishedContent.libraryId;
    if (refused.contains(id)) return Future.error(http.Response('', 400));
    uploading.add(published(id));
    return Future.value(
      PublishContentResponse(
        publishedContent: PublishedContent(id: published(id), publishedAt: timex.formatISO8601(timex.inf)),
      ),
    );
  }

  Future<PublishedContentSearchResponse> search(PublishedContentSearchRequest req) {
    searches++;
    if (unavailable) return Future.error(http.Response('', 400));
    if (req.hasFailed()) {
      return Future.value(PublishedContentSearchResponse(items: failed.map((id) => PublishedContent(id: id))));
    }
    final all = [...backlog, ...uploading.map((id) => PublishedContent(id: id))];
    final after = all.indexWhere((c) => c.id == req.sync) + 1;
    return Future.value(PublishedContentSearchResponse(items: all.skip(after).take(req.limit.toInt())));
  }
}

Widget _build(
  List<PublishItem> items, {
  _Daemon? daemon,
  VoidCallback? onPublished,
  String youtube = '',
}) {
  final d = daemon ?? _Daemon();
  return ScopeCommunity.fake(
    PublishConfirmation(
      items: items,
      community: Community(id: _communityId, url: 'https://test.community', description: 'Test Community'),
      onPublished: onPublished ?? () {},
      interval: _interval,
    ),
    youtube: APIYouTube.fake(status: ({options = const []}) => Future.value(YouTubeStatus(id: youtube))),
    publishing: APIPublishing.fake(
      publish: (cid, req, {options = const []}) => d.publish(cid, req),
      search: (cid, {options = const [], req}) => d.search(req!),
    ),
  );
}

// the progress of an upload is animated until it completes, so the tests cannot settle.
Future<void> _tap(WidgetTester tester, String text) async {
  await tester.tap(find.text(text));
  await tester.pumpN(30);
}

Future<void> _tick(WidgetTester tester) async {
  await tester.pump(_interval);
  await tester.pumpN(5);
}

// stops the polling and drains the timers of the completed uploads.
Future<void> _close(WidgetTester tester) async {
  await tester.pumpWidget(const SizedBox());
  await tester.pump(const Duration(seconds: 5));
}

void main() {
  group('PublishConfirmation', () {
    testWidgets('renders the community and the items', (tester) async {
      await tester.pumpApp(_build([_item(), _item(id: 'b', description: 'My Audio', mimetype: 'audio/mp3')]));
      await tester.pumpAndSettle();

      expect(find.byType(CommunityDetail), findsOneWidget);
      expect(find.text('My Video'), findsOneWidget);
      expect(find.text('My Audio'), findsOneWidget);
      expect(find.text('Publish 2 items'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('cross-post is only offered for videos', (tester) async {
      await tester.pumpApp(_build([_item(), _item(id: 'b', description: 'My Audio', mimetype: 'audio/mp3')]));
      await tester.pumpAndSettle();

      await _tap(tester, 'My Audio');
      expect(find.text('Cross-post to YouTube'), findsNothing);
      await _tap(tester, 'My Video');
      expect(find.text('Cross-post to YouTube'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('cross-post requires a linked account', (tester) async {
      await tester.pumpApp(_build([_item()]));
      await tester.pumpAndSettle();
      await _tap(tester, 'My Video');

      expect(tester.widget<CheckboxListTile>(find.byType(CheckboxListTile)).onChanged, isNull);
    });

    testWidgets('publishes each item in order with its own settings', (tester) async {
      final daemon = _Daemon();
      await tester.pumpApp(
        _build(
          [_item(), _item(id: 'b', description: 'Second')],
          daemon: daemon,
          youtube: 'google-123',
        ),
      );
      await tester.pumpAndSettle();

      await _tap(tester, 'Second');
      tester.widget<CheckboxListTile>(find.byType(CheckboxListTile)).onChanged!(true);
      await tester.pumpAndSettle();
      await _tap(tester, 'Publish 2 items');

      expect(
        daemon.requests
            .map((r) => r.publishedContent)
            .map((c) => (c.communityId, c.libraryId, c.knownMediaId, c.oauthGoogleId)),
        equals([(_communityId, 'a', 'known-a', ''), (_communityId, 'b', 'known-b', 'google-123')]),
      );
      expect(tester.takeException(), isNull);
      await _close(tester);
    });

    testWidgets('follows the uploads until they complete', (tester) async {
      final daemon = _Daemon();
      final items = [_item(), _item(id: 'b', description: 'Second')];
      var published = false;
      await tester.pumpApp(_build(items, daemon: daemon, onPublished: () => published = true));
      await tester.pumpAndSettle();
      await _tap(tester, 'Publish 2 items');
      expect(find.text('0 of 2 uploaded'), findsOneWidget);

      daemon.uploading.remove(_Daemon.published('a'));
      await _tick(tester);
      expect(items.map((i) => i.status), equals([PublishStatus.completed, PublishStatus.uploading]));
      expect(find.text('1 of 2 uploaded'), findsOneWidget);

      daemon.uploading.clear();
      await _tick(tester);
      expect(find.text('2 of 2 uploaded'), findsOneWidget);
      expect(find.text('100.00%'), findsNWidgets(2));

      final searches = daemon.searches;
      await _tick(tester);
      expect(daemon.searches, equals(searches), reason: 'nothing left to follow');

      await _tap(tester, 'Done');
      expect(published, isTrue);
      expect(tester.takeException(), isNull);
      await _close(tester);
    });

    testWidgets('content that was already uploaded completes immediately', (tester) async {
      final item = _item();
      await tester.pumpApp(
        ScopeCommunity.fake(
          PublishConfirmation(
            items: [item],
            community: Community(id: _communityId),
            onPublished: () {},
          ),
          publishing: APIPublishing.fake(
            publish: (cid, req, {options = const []}) => Future.value(
              PublishContentResponse(
                publishedContent: PublishedContent(id: 'p', publishedAt: '2025-01-01T00:00:00Z'),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      await _tap(tester, 'Publish 1 item');

      expect(item.status, equals(PublishStatus.completed));
      await _close(tester);
    });

    testWidgets('only items that were refused are retried', (tester) async {
      final daemon = _Daemon()..refused.add('a');
      final items = [_item(), _item(id: 'b', description: 'Second')];
      await tester.pumpApp(_build(items, daemon: daemon));
      await tester.pumpAndSettle();
      await _tap(tester, 'Publish 2 items');
      expect(items.map((i) => i.status), equals([PublishStatus.failed, PublishStatus.uploading]));

      daemon.refused.clear();
      await _tap(tester, 'Retry 1 failed');

      expect(daemon.requests.map((r) => r.publishedContent.libraryId), equals(['a', 'b', 'a']));
      expect(items.map((i) => i.status), everyElement(PublishStatus.uploading));
      expect(tester.takeException(), isNull);
      await _close(tester);
    });

    testWidgets('an upload the daemon failed can be retried', (tester) async {
      final daemon = _Daemon();
      final item = _item();
      await tester.pumpApp(_build([item], daemon: daemon));
      await tester.pumpAndSettle();
      await _tap(tester, 'Publish 1 item');

      daemon.failed.add(_Daemon.published('a'));
      await _tick(tester);

      expect(item.status, equals(PublishStatus.failed));
      expect(find.text('Retry 1 failed'), findsOneWidget);
      expect(tester.takeException(), isNull);
      await _close(tester);
    });

    testWidgets('a failed poll is tried again', (tester) async {
      final daemon = _Daemon()..unavailable = true;
      final item = _item();
      await tester.pumpApp(_build([item], daemon: daemon));
      await tester.pumpAndSettle();
      await _tap(tester, 'Publish 1 item');
      daemon.uploading.clear();

      await _tick(tester);
      expect(daemon.searches, greaterThan(0));
      expect(item.status, equals(PublishStatus.uploading));

      daemon.unavailable = false;
      await _tick(tester);
      expect(item.status, equals(PublishStatus.completed));
      expect(tester.takeException(), isNull);
      await _close(tester);
    });

    testWidgets('finds an upload beyond the first page', (tester) async {
      final daemon = _Daemon()
        ..backlog.addAll(List.generate(150, (i) => PublishedContent(id: uuidx.withSuffix(i + 1))));
      final item = _item();
      await tester.pumpApp(_build([item], daemon: daemon));
      await tester.pumpAndSettle();
      await _tap(tester, 'Publish 1 item');
      await _tick(tester);

      expect(daemon.searches, equals(3), reason: 'the failures and two pages of uploads');
      expect(item.status, equals(PublishStatus.uploading));
      await _close(tester);
    });

    testWidgets('stops following the uploads when closed', (tester) async {
      final daemon = _Daemon();
      await tester.pumpApp(_build([_item()], daemon: daemon));
      await tester.pumpAndSettle();
      await _tap(tester, 'Publish 1 item');
      await _close(tester);

      final searches = daemon.searches;
      await tester.pump(_interval * 3);
      expect(daemon.searches, equals(searches));
      expect(tester.takeException(), isNull);
    });

    testWidgets('warns about items sharing a filename', (tester) async {
      await tester.pumpApp(_build([_item(), _item(id: 'b'), _item(id: 'c', description: 'Unique')]));
      await tester.pumpAndSettle();

      expect(find.textContaining('shares its filename'), findsNWidgets(2));
    });

    testWidgets('renders without overflow', (tester) async {
      final entry = _resolutions.currentValue!;
      final daemon = _Daemon()..refused.add('b');

      await tester.pumpApp(
        physicalSize: entry.value,
        _build([_item(), _item(id: 'b')], daemon: daemon),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      await _tap(tester, 'Publish 2 items');
      expect(tester.takeException(), isNull);
      await _close(tester);
    }, variant: _resolutions);
  });
}
