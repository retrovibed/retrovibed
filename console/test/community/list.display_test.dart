import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/community/community.button.discover.dart';
import 'package:retrovibed/community/list.display.dart';
import 'package:retrovibed/community/community.pb.dart';
import 'package:retrovibed/community/api.dart';
import 'package:retrovibed/community/api.scope.dart';
import 'package:retrovibed/testing/widget_tester_extensions.dart';

final _resolutions = Resolutions.variant();

Future<CommunitySearchResponse> _empty(
  CommunitySearchRequest req, {
  List<httpx.Option> options = const [],
}) async {
  return CommunitySearchResponse(items: []);
}

Future<CommunitySearchResponse> _noop(
  CommunitySearchRequest req, {
  List<httpx.Option> options = const [],
}) => Completer<CommunitySearchResponse>().future;

Future<CommunitySearchResponse> _withCommunities(
  CommunitySearchRequest req, {
  List<httpx.Option> options = const [],
}) async {
  return CommunitySearchResponse(
    items: [
      Community(id: '1', description: 'Alpha community', url: 'https://alpha.community.retrovibe.space'),
      Community(id: '2', description: 'Beta community', url: 'https://beta.community.retrovibe.space'),
    ],
  );
}

Future<CommunitySearchResponse> _withSubscription(
  CommunitySearchRequest req, {
  List<httpx.Option> options = const [],
}) async {
  return CommunitySearchResponse(
    items: [
      Community(
        id: '1',
        url: 'https://alpha.community.retrovibe.space',
        accountId: 'other',
        subscribedAt: '2026-03-20T00:00:00Z',
      ),
      Community(id: '2', url: 'https://beta.community.retrovibe.space', accountId: 'other'),
    ],
  );
}

void main() {
  group('ListDisplay', () {
    group('resolutions - loading state', () {
      testWidgets('renders without overflow', (WidgetTester tester) async {
        final entry = _resolutions.currentValue!;
        await tester.pumpApp(
          physicalSize: entry.value,
          ScopeCommunity.fake(ListDisplay(), communities: APICommunities.fake(search: _noop)),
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
          ScopeCommunity.fake(ListDisplay(), communities: APICommunities.fake(search: _empty)),
        );
        await tester.pumpAndSettle();

        expect(find.text('No communities found'), findsOneWidget);
        expect(tester.takeException(), isNull);
      }, variant: _resolutions);
    });

    group('resolutions - with communities', () {
      testWidgets('renders without overflow', (WidgetTester tester) async {
        final entry = _resolutions.currentValue!;
        await tester.pumpApp(
          physicalSize: entry.value,
          ScopeCommunity.fake(ListDisplay(), communities: APICommunities.fake(search: _withCommunities)),
        );
        await tester.pumpAndSettle();

        expect(
          find.textContaining('alpha'),
          findsOneWidget,
        );
        expect(find.textContaining('beta'), findsOneWidget);
        expect(tester.takeException(), isNull);
      }, variant: _resolutions);
    });

    testWidgets('filters by genre', (tester) async {
      final requested = <List<String>>[];

      Future<CommunitySearchResponse> search(
        CommunitySearchRequest req, {
        List<httpx.Option> options = const [],
      }) async {
        requested.add(req.genres.toList());
        return CommunitySearchResponse(next: req, items: []);
      }

      await tester.pumpApp(
        physicalSize: Size(1280, 720),
        ScopeCommunity.fake(ListDisplay(), communities: APICommunities.fake(search: search)),
      );
      await tester.pumpAndSettle();

      for (final typed in ['@', '@genre:', '@genre:news.daily']) {
        await tester.enterText(find.byType(EditableText).first, typed);
        await tester.pumpAndSettle();
      }
      await tester.tap(find.text('news.daily'));
      await tester.pumpAndSettle();
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();

      expect(requested.first, isEmpty);
      expect(requested.last, [lucene.newsGenres['news.daily']]);
      expect(tester.takeException(), isNull);
    });

    testWidgets('adds the discovered communities to the local ones', (tester) async {
      final discovered = StreamController<Community>();
      await tester.pumpApp(
        physicalSize: Size(1280, 720),
        ScopeCommunity.fake(
          ListDisplay(),
          communities: APICommunities.fake(
            search: _withCommunities,
            discover: (req, {options = const []}) => discovered.stream,
          ),
        ),
      );
      await tester.pump();
      await tester.pump();
      expect(find.textContaining('alpha'), findsOneWidget);

      discovered.add(Community(id: '2', url: 'https://renamed.community.retrovibe.space'));
      discovered.add(Community(id: '3', url: 'https://gamma.community.retrovibe.space'));
      await tester.pump();
      await tester.pump();
      expect(find.textContaining('alpha'), findsOneWidget);
      expect(find.textContaining('beta'), findsNothing);
      expect(find.textContaining('renamed'), findsOneWidget);
      expect(find.textContaining('gamma'), findsOneWidget);

      // failures are the button's.
      discovered.addError(http.Response('', 402));
      await tester.pumpAndSettle();
      expect(find.textContaining('gamma'), findsOneWidget);
      expect(find.text('this feature requires an upgraded plan'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('keeps what is discovered before the local search answers', (tester) async {
      final local = Completer<CommunitySearchResponse>();
      await tester.pumpApp(
        physicalSize: Size(1280, 720),
        ScopeCommunity.fake(
          ListDisplay(),
          communities: APICommunities.fake(
            search: (req, {options = const []}) => local.future,
            discover: (req, {options = const []}) =>
                Stream.value(Community(id: '3', url: 'https://gamma.community.retrovibe.space')),
          ),
        ),
      );
      await tester.pump();
      await tester.pump();

      local.complete(_withCommunities(CommunitySearchRequest()));
      await tester.pumpAndSettle();
      expect(find.textContaining('alpha'), findsOneWidget);
      expect(find.textContaining('gamma'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('loading ends with the local search', (tester) async {
      await tester.pumpApp(
        physicalSize: Size(1280, 720),
        ScopeCommunity.fake(
          ListDisplay(),
          communities: APICommunities.fake(
            search: _empty,
            discover: (req, {options = const []}) => StreamController<Community>().stream,
          ),
        ),
      );
      await tester.pump();
      await tester.pump();

      expect(find.text('No communities found'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('every refresh discovers again', (tester) async {
      final started = <String>[];
      await tester.pumpApp(
        physicalSize: Size(1280, 720),
        ScopeCommunity.fake(
          ListDisplay(),
          communities: APICommunities.fake(
            search: (req, {options = const []}) async => CommunitySearchResponse(next: req),
            discover: (req, {options = const []}) {
              started.add(req.query);
              return started.length == 1 ? Stream.value(Community(id: '1', url: 'https://alpha')) : Stream.empty();
            },
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(started, ['']);
      expect(find.textContaining('alpha'), findsOneWidget);

      for (var i = 0; i < 2; i++) {
        await tester.enterText(find.byType(EditableText).first, 'jazz');
        await tester.testTextInput.receiveAction(TextInputAction.done);
        await tester.pumpAndSettle();
      }
      expect(started, ['', 'jazz', 'jazz']);
      expect(find.textContaining('alpha'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('discovers when searching from the overflow menu', (tester) async {
      var started = 0;
      await tester.pumpApp(
        physicalSize: Size(360, 800),
        theme: ThemeData(extensions: const [ds.Defaults(desktop: false, mobile: true)]),
        ScopeCommunity.fake(
          ListDisplay(),
          communities: APICommunities.fake(
            search: (req, {options = const []}) async => CommunitySearchResponse(next: req),
            discover: (req, {options = const []}) {
              started++;
              return Stream.empty();
            },
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(started, 1);
      expect(find.byType(DiscoverButton), findsOneWidget);

      await tester.tap(find.byIcon(Icons.more_vert).first);
      await tester.pumpAndSettle();
      expect(find.byType(DiscoverButton), findsNothing);
      await tester.tap(find.byIcon(Icons.search_rounded));
      await tester.pumpAndSettle();
      expect(started, 2);
      expect(tester.takeException(), isNull);
    });

    group('subscription status', () {
      testWidgets('subscribed community shows check_circle', (tester) async {
        await tester.pumpApp(
          physicalSize: Size(1280, 720),
          ScopeCommunity.fake(ListDisplay(), communities: APICommunities.fake(search: _withSubscription)),
        );
        await tester.pumpAndSettle();

        expect(find.byIcon(Icons.check_circle), findsOneWidget);
        expect(find.byIcon(Icons.add_circle_outline), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('tapping subscribe icon updates to subscribed', (tester) async {
        String? subscribed;

        Future<CommunitySearchResponse> search(
          CommunitySearchRequest req, {
          List<httpx.Option> options = const [],
        }) async => CommunitySearchResponse(
          items: [Community(id: '1', url: 'https://alpha.community.retrovibe.space', accountId: 'other')],
        );

        Future<CommunitySubscribeResponse> subscribe(String id, {List<httpx.Option> options = const []}) async {
          subscribed = id;
          return CommunitySubscribeResponse(
            community: Community(
              id: id,
              url: 'https://alpha.community.retrovibe.space',
              accountId: 'other',
              subscribedAt: '2026-03-20T00:00:00Z',
            ),
          );
        }

        await tester.pumpApp(
          physicalSize: Size(1280, 720),
          ScopeCommunity.fake(
            ListDisplay(),
            communities: APICommunities.fake(search: search, subscribe: subscribe),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byIcon(Icons.add_circle_outline), findsOneWidget);
        expect(find.byIcon(Icons.check_circle), findsNothing);

        await tester.tap(find.byIcon(Icons.add_circle_outline));
        await tester.pumpAndSettle();

        expect(subscribed, '1');
        expect(find.byIcon(Icons.check_circle), findsOneWidget);
        expect(find.byIcon(Icons.add_circle_outline), findsNothing);
        expect(tester.takeException(), isNull);
      });
    });
  });
}
