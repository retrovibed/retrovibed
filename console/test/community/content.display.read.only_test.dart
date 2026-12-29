import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/community/content.detail.dart';
import 'package:retrovibed/community/content.display.read.only.dart';
import 'package:retrovibed/community.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

Community _testCommunity({String? nextSyncAt}) => Community(
  id: 'community-1',
  url: 'https://testdomain.community.retrovibe.space',
  description: 'A test community',
  nextSyncAt: nextSyncAt ?? DateTime.now().toUtc().add(const Duration(hours: 1)).toIso8601String(),
);

Future<PublishedContentSearchResponse> _empty(
  String id, {
  List<httpx.Option> options = const [],
  PublishedContentSearchRequest? req,
}) async {
  final r = req ?? PublishedContentSearchRequest(offset: ds.Int64(0), limit: ds.Int64(100));
  return PublishedContentSearchResponse(items: [], next: r);
}

Future<PublishedContentSearchResponse> _noop(
  String id, {
  List<httpx.Option> options = const [],
  PublishedContentSearchRequest? req,
}) => Completer<PublishedContentSearchResponse>().future;

Future<PublishedContentSearchResponse> _withContent(
  String id, {
  List<httpx.Option> options = const [],
  PublishedContentSearchRequest? req,
}) async {
  final r = req ?? PublishedContentSearchRequest(offset: ds.Int64(0), limit: ds.Int64(100));
  return PublishedContentSearchResponse(
    next: r,
    items: [
      PublishedContent(
        id: 'pc-1',
        communityId: 'community-1',
        title: 'Movie One',
        mimetype: 'video/mp4',
        bytes: ds.Int64(1500000000),
        publishedAt: '2026-01-15T10:00:00Z',
      ),
      PublishedContent(
        id: 'pc-2',
        communityId: 'community-1',
        title: 'Movie Two',
        mimetype: 'video/mp4',
        bytes: ds.Int64(800000000),
        publishedAt: '2026-02-10T14:30:00Z',
      ),
    ],
  );
}

Future<PublishedContentSearchResponse> _withLongContent(
  String id, {
  List<httpx.Option> options = const [],
  PublishedContentSearchRequest? req,
}) async {
  final r = req ?? PublishedContentSearchRequest(offset: ds.Int64(0), limit: ds.Int64(100));
  return PublishedContentSearchResponse(
    next: r,
    items: [
      PublishedContent(
        id: 'pc-long',
        communityId: 'community-1',
        title: 'A' * 200,
        mimetype: 'video/mp4',
        bytes: ds.Int64(1500000000),
        publishedAt: '2026-01-15T10:00:00Z',
      ),
    ],
  );
}

Future<PublishedContentSearchResponse> _404(
  String id, {
  List<httpx.Option> options = const [],
  PublishedContentSearchRequest? req,
}) => Future.error(http.Response('not found', 404));

void main() {
  group('ContentDisplayReadOnly', () {
    group('resolutions - loading state', () {
      testWidgets('renders without overflow', (WidgetTester tester) async {
        final entry = _resolutions.currentValue!;
        await tester.pumpApp(
          physicalSize: entry.value,
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _noop),
          ),
        );
        await tester.pump();

        expect(tester.takeException(), isNull);
      }, variant: _resolutions);
    });

    group('resolutions - empty state', () {
      testWidgets('renders without overflow', (WidgetTester tester) async {
        final entry = _resolutions.currentValue!;
        await tester.pumpApp(
          physicalSize: entry.value,
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _empty),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('No content published yet'), findsOneWidget);
        expect(tester.takeException(), isNull);
      }, variant: _resolutions);
    });

    group('resolutions - with content', () {
      testWidgets('renders without overflow', (WidgetTester tester) async {
        final entry = _resolutions.currentValue!;
        await tester.pumpApp(
          physicalSize: entry.value,
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _withContent),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      }, variant: _resolutions);
    });

    group('resolutions - long content text overflow', () {
      testWidgets('ellipsizes without overflow', (WidgetTester tester) async {
        final entry = _resolutions.currentValue!;
        await tester.pumpApp(
          physicalSize: entry.value,
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _withLongContent),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      }, variant: _resolutions);
    });

    group('constrained parent', () {
      testWidgets('renders inside tight SizedBox without overflow', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          SizedBox(
            width: 320,
            height: 480,
            child: ScopeCommunity.fake(
              ContentDisplayReadOnly(community: _testCommunity()),
              publishing: APIPublishing.fake(search: _withContent),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('empty state inside tight SizedBox', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          SizedBox(
            width: 320,
            height: 480,
            child: ScopeCommunity.fake(
              ContentDisplayReadOnly(community: _testCommunity()),
              publishing: APIPublishing.fake(search: _empty),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('No content published yet'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    });

    group('unconstrained parent', () {
      testWidgets('renders inside SingleChildScrollView without overflow', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          SingleChildScrollView(
            child: ScopeCommunity.fake(
              ContentDisplayReadOnly(community: _testCommunity()),
              publishing: APIPublishing.fake(search: _withContent),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
      });

      testWidgets('empty state inside SingleChildScrollView', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          SingleChildScrollView(
            child: ScopeCommunity.fake(
              ContentDisplayReadOnly(community: _testCommunity()),
              publishing: APIPublishing.fake(search: _empty),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('No content published yet'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    });

    group('content display', () {
      testWidgets('shows content rows after loading', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _withContent),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('Movie One'), findsOneWidget);
        expect(find.text('Movie Two'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('no delete buttons shown', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _withContent),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byIcon(Icons.delete), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('detail is not built before tap', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _withContent),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byType(PublishedContentDetail, skipOffstage: false), findsNothing);
        expect(tester.takeException(), isNull);
      });

      testWidgets('tapping row makes detail visible', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _withContent),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.text('Movie One'));
        await tester.pump();

        expect(find.byType(PublishedContentDetail), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('tapping row twice collapses detail', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _withContent),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.text('Movie One'));
        await tester.pump();
        expect(find.byType(PublishedContentDetail), findsOneWidget);

        await tester.tap(find.text('Movie One'));
        await tester.pump();
        expect(find.byType(PublishedContentDetail), findsNothing);
        expect(tester.takeException(), isNull);
      });
    });

    group('404 response', () {
      testWidgets('shows empty state without error', (tester) async {
        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity()),
            publishing: APIPublishing.fake(search: _404),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('No content published yet'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    });

    group('staleness / auto-resync', () {
      testWidgets('stale community triggers apiresync on mount, not apisearch', (tester) async {
        bool apisearchCalled = false;
        Future<PublishedContentSearchResponse> failSearch(
          String id, {
          List<httpx.Option> options = const [],
          PublishedContentSearchRequest? req,
        }) async {
          apisearchCalled = true;
          throw StateError('apisearch should not be called for a stale community');
        }

        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(
              community: _testCommunity(
                nextSyncAt: DateTime.now().toUtc().subtract(const Duration(hours: 1)).toIso8601String(),
              ),
            ),
            communities: APICommunities.fake(resync: _withContent),
            publishing: APIPublishing.fake(search: failSearch),
          ),
        );
        await tester.pumpAndSettle();

        expect(apisearchCalled, isFalse);
        expect(find.text('Movie One'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('fresh community calls apisearch, not apiresync', (tester) async {
        bool apiresyncCalled = false;
        Future<PublishedContentSearchResponse> failResync(
          String id, {
          List<httpx.Option> options = const [],
          PublishedContentSearchRequest? req,
        }) async {
          apiresyncCalled = true;
          throw StateError('apiresync should not be called for a fresh community');
        }

        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(
              community: _testCommunity(
                nextSyncAt: DateTime.now().toUtc().add(const Duration(minutes: 50)).toIso8601String(),
              ),
            ),
            communities: APICommunities.fake(resync: failResync),
            publishing: APIPublishing.fake(search: _withContent),
          ),
        );
        await tester.pumpAndSettle();

        expect(apiresyncCalled, isFalse);
        expect(find.text('Movie One'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('never-synced community (empty next_sync_at) triggers apiresync', (tester) async {
        bool apiresyncCalled = false;
        Future<PublishedContentSearchResponse> captureResync(
          String id, {
          List<httpx.Option> options = const [],
          PublishedContentSearchRequest? req,
        }) {
          apiresyncCalled = true;
          return _withContent(id, options: options, req: req);
        }

        await tester.pumpApp(
          physicalSize: const Size(1280, 720),
          ScopeCommunity.fake(
            ContentDisplayReadOnly(community: _testCommunity(nextSyncAt: '')),
            communities: APICommunities.fake(resync: captureResync),
            publishing: APIPublishing.fake(search: _noop),
          ),
        );
        await tester.pumpAndSettle();

        expect(apiresyncCalled, isTrue);
        expect(find.text('Movie One'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    });
  });
}
