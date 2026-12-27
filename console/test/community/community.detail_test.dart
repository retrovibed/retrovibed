import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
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

    testWidgets('description has no leading indent when there is no domain', (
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

    testWidgets('displays description when not empty', (
      WidgetTester tester,
    ) async {
      final community = Community(
        url: 'https://example.community.retrovibe.space',
        description: 'A test community',
        createdAt: '2024-01-15T14:30:00Z',
      );

      await tester.pumpApp(CommunityDetail(community: community));
      await tester.pumpAndSettle();

      expect(find.textContaining('A test community'), findsOneWidget);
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

      expect(tester.widgetList<Chip>(find.byType(Chip)).map((c) => (c.label as Text).data), ['news', 'news.business']);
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

      // Only the url Row and timestamp should be present — no description text
      final column = tester.widget<Column>(find.byType(Column).first);
      // 2 children: url Row, Timestamp
      expect(column.children.length, equals(2));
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

      expect(find.text('Created: '), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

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
