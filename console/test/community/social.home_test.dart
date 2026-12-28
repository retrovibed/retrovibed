import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/community/api.dart';
import 'package:retrovibed/community/api.scope.dart';
import 'package:retrovibed/community/social.home.dart';
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/testing/widget_tester_extensions.dart';

void main() {
  group('SocialHome', () {
    testWidgets('adds the discovered communities to the local ones', (tester) async {
      final discovered = StreamController<Community>();
      await tester.pumpApp(
        physicalSize: Size(1280, 720),
        media.ScopeMedia.fake(
          ScopeCommunity.fake(
            SocialHome(
              mode: ValueNotifier(media.SearchMode.social),
              onModeChanged: (_) {},
              search: ValueNotifier(media.MediaSearchState(next: media.MediaSearchRequest(), count: 0)),
            ),
            communities: APICommunities.fake(
              search: (req, {options = const []}) async => CommunitySearchResponse(
                next: req,
                items: [Community(id: '1', url: 'https://alpha.community.retrovibe.space')],
              ),
              discover: (req, {options = const []}) => discovered.stream,
            ),
          ),
        ),
      );
      await tester.pump();
      await tester.pump();
      expect(find.text('https://alpha.community.retrovibe.space'), findsOneWidget);

      discovered.add(Community(id: '2', url: 'https://beta.community.retrovibe.space'));
      await tester.pump();
      await tester.pump();
      expect(find.text('https://alpha.community.retrovibe.space'), findsOneWidget);
      expect(find.text('https://beta.community.retrovibe.space'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });
}
