import 'dart:convert';
import 'dart:io';
import 'package:flutter/rendering.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/caching.dart' as caching;
import 'package:retrovibed/design.kit/image.cache.dart' as imagecache;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/testing/widget_tester_extensions.dart';
import 'package:retrovibed/community/community.detail.dart';
import 'package:retrovibed/community/community.pb.dart';

void main() {
  group('CommunityDetail', () {
    testWidgets('displays url', (WidgetTester tester) async {
      final community = Community(
        url: 'https://testdomain.community.retrovibe.space',
        description: '',
        createdAt: '2024-01-15T14:30:00Z',
      );

      await tester.pumpApp(CommunityDetail(community: community));
      await tester.pumpAndSettle();

      expect(
        find.text('testdomain'),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    });

    testWidgets('only shows the description when there is no domain', (
      WidgetTester tester,
    ) async {
      final community = Community(
        url: '',
        description: 'grant.biz',
        createdAt: '2024-01-15T14:30:00Z',
      );

      await tester.pumpApp(CommunityDetail(community: community));
      await tester.pumpAndSettle();

      final text = tester.widget<Text>(find.textContaining('grant.biz'));
      expect(text.textSpan!.toPlainText(), 'grant.biz');
      expect(tester.takeException(), isNull);
    });

    testWidgets('the description is the title and the url is faint', (WidgetTester tester) async {
      await tester.pumpApp(
        CommunityDetail(
          community: Community(
            url: 'https://feeds.example.com/podcast.xml',
            description: 'A test community',
            createdAt: '2024-01-15T14:30:00Z',
          ),
        ),
      );
      await tester.pumpAndSettle();

      final found = find.textContaining('A test community');
      final theme = Theme.of(tester.element(found));
      final [title, url] = (tester.widget<Text>(found).textSpan! as TextSpan).children!.cast<TextSpan>();
      expect(title.text, 'A test community');
      expect(title.style, theme.textTheme.titleLarge);
      expect(url.text, '  https://feeds.example.com/podcast.xml');
      expect(url.style?.color, theme.disabledColor);
      expect(tester.takeException(), isNull);
    });

    testWidgets('displays the poster', (WidgetTester tester) async {
      final tmp = Directory.systemTemp.createTempSync('community_detail_test_');
      addTearDown(() => tmp.deleteSync(recursive: true));
      Directory('${tmp.path}/images').createSync();
      caching.setglobal(caching.DirsWellKnown(cache: tmp.path));

      const url = 'https://example.com/poster.png';
      const pixel = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==';
      final cached = await tester.runAsync(() => imagecache.cached(url, () async => base64Decode(pixel)));

      await tester.pumpApp(
        CommunityDetail(
          community: Community(description: 'A test community', posterUrl: url, createdAt: '2024-01-15T14:30:00Z'),
        ),
      );
      await tester.pumpAndSettle();

      expect((tester.widget<Image>(find.byType(Image)).image as FileImage).file.path, cached!.path);
      final poster = tester.getRect(find.byType(Image));
      expect(poster.size, const Size(48, 48));
      expect(tester.getRect(find.textContaining('A test community')).left - poster.right, ds.Defaults.kSpacing);
      expect(find.byIcon(Icons.image_outlined), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('is blank when there is no poster', (WidgetTester tester) async {
      await tester.pumpApp(CommunityDetail(community: Community(createdAt: '2024-01-15T14:30:00Z')));
      await tester.pumpAndSettle();

      expect(find.byType(Image), findsNothing);
      expect(find.byIcon(Icons.image_outlined), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('displays the genres', (WidgetTester tester) async {
      await tester.pumpApp(
        CommunityDetail(
          community: Community(
            url: 'https://example.community.retrovibe.space',
            createdAt: '2024-01-15T14:30:00Z',
            genres: '00042014-0010-0692-0c00-00000400a008',
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(tester.widgetList<Chip>(find.byType(Chip)).map((c) => (c.label as Text).data), ['news', 'business']);
      expect(tester.takeException(), isNull);
    });

    testWidgets('hides the genres when there are none', (WidgetTester tester) async {
      await tester.pumpApp(CommunityDetail(community: Community(createdAt: '2024-01-15T14:30:00Z')));
      await tester.pumpAndSettle();

      expect(find.byType(Chip), findsNothing);
    });

    testWidgets('hides description when empty', (WidgetTester tester) async {
      final community = Community(
        url: 'https://example.community.retrovibe.space',
        description: '',
        createdAt: '2024-01-15T14:30:00Z',
      );

      await tester.pumpApp(CommunityDetail(community: community));
      await tester.pumpAndSettle();

      final title = tester.widget<Text>(find.textContaining('example'));
      expect(title.textSpan!.toPlainText(), 'example');
      expect(tester.takeException(), isNull);
    });

    testWidgets('displays created timestamp', (WidgetTester tester) async {
      final community = Community(
        url: 'https://example.community.retrovibe.space',
        description: '',
        createdAt: '2024-01-15T14:30:00Z',
      );

      await tester.pumpApp(CommunityDetail(community: community));
      await tester.pumpAndSettle();

      final found = find.textContaining('2024');
      final theme = Theme.of(tester.element(found));
      final style = tester.widget<RichText>(find.descendant(of: found, matching: find.byType(RichText))).text.style;
      expect(find.text('Created: '), findsNothing);
      expect(style?.color, theme.disabledColor);
      expect(style?.fontSize, theme.textTheme.labelSmall?.fontSize);
      expect(tester.takeException(), isNull);
    });

    for (final (width, inline) in [(780.0, true), (320.0, false)]) {
      testWidgets('created is ${inline ? 'beside' : 'below'} the title at $width', (WidgetTester tester) async {
        await tester.pumpApp(
          Center(
            child: SizedBox(
              width: width,
              child: CommunityDetail(
                community: Community(description: 'A test community', createdAt: '2024-01-15T14:30:00Z'),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        final title = tester.getRect(find.textContaining('A test community'));
        final created = tester.getRect(find.textContaining('2024'));
        expect(created.top >= title.bottom, !inline);
        expect(created.left >= title.right, inline);
        if (inline) {
          final [a, b] = ['A test community', '2024'].map((text) {
            final p = tester.renderObject<RenderParagraph>(
              find.descendant(of: find.textContaining(text), matching: find.byType(RichText)),
            );
            return p.localToGlobal(Offset(0, p.getDryBaseline(p.constraints, TextBaseline.alphabetic)!)).dy;
          }).toList();
          expect(b, moreOrLessEquals(a, epsilon: 0.5));
        }
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('shows lock icon when hidden', (WidgetTester tester) async {
      final community = Community(
        url: 'https://secret.community.retrovibe.space',
        description: '',
        createdAt: '2024-01-15T14:30:00Z',
        hidden: true,
      );

      await tester.pumpApp(CommunityDetail(community: community));
      await tester.pumpAndSettle();

      expect(find.byIcon(Icons.lock), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('hides lock icon when not hidden', (WidgetTester tester) async {
      final community = Community(
        url: 'https://public.community.retrovibe.space',
        description: '',
        createdAt: '2024-01-15T14:30:00Z',
      );

      await tester.pumpApp(CommunityDetail(community: community));
      await tester.pumpAndSettle();

      expect(find.byIcon(Icons.lock), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('renders without error in Expanded within Row', (
      WidgetTester tester,
    ) async {
      final community = Community(
        url: 'https://a-very-long-domain-name-that-might-overflow.community.retrovibe.space',
        description: 'A description that is also quite long and verbose',
        createdAt: '2024-01-15T14:30:00Z',
      );

      await tester.pumpApp(
        Row(
          children: [
            Expanded(child: CommunityDetail(community: community)),
            SizedBox(width: 50),
          ],
        ),
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    });
  });
}
