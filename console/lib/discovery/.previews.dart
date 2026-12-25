import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:faker/faker.dart';
import 'package:retrovibed/fakerx.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/library/api.dev.dart' as libfake;
import 'recent.list.dart';
import 'recent.dart';
import 'recommendations.dart';

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

Future<media.RecentSearchResponse> latest(
  media.RecentSearchRequest req, {
  String? host,
  List<httpx.Option> options = const [],
}) {
  return Future.value(
    media.RecentSearchResponse(
      items: [
        media.RecentRecordRequest(
          id: faker.uuid.Int(1),
          media: media.Media(description: 'Sample Movie Title'),
          duration: faker.int64.random(min: 999),
          position: faker.int64.random(max: 999),
        ),
        media.RecentRecordRequest(
          id: faker.uuid.Int(2),
          media: media.Media(description: 'Another Show Episode'),
          duration: faker.int64.random(min: 999),
          position: faker.int64.random(max: 999),
        ),
      ],
    ),
  );
}

@Preview(name: 'Recent List', wrapper: wrapper)
Widget recent() {
  return authn.AuthzCache<authn.AuthzMeta>(
    RecentList(mimex.video, latest: latest),
    current: (context, {host}) => meta.authz.fake(),
  );
}

Future<lib.RecentSearchResponse> _recentMany(
  lib.RecentSearchRequest req, {
  String? host,
  List<httpx.Option> options = const [],
}) {
  return Future.syncValue(
    lib.RecentSearchResponse(items: List.generate(20, (i) => libfake.recent.zero()..id = faker.uuid.Int(i))),
  );
}

// bounded vertical parent so drags that leak out of the carousel are visible,
// both standalone and inside the preview app's own (unbounded) scroll view.
Widget _scrolling(Widget carousel) {
  return SizedBox(
    height: 600,
    child: SingleChildScrollView(
      child: Column(
        children: [const SizedBox(height: 200), carousel, const SizedBox(height: 800)],
      ),
    ),
  );
}

Widget _authz(Widget child) {
  return authn.AuthzCache<authn.AuthzMeta>(child, current: (context, {host}) => meta.authz.fake());
}

// tap a card (highlight should activate), drag horizontally, try vertical drags on the carousel.
@Preview(name: 'Discovery - Recent carousel', wrapper: wrapper)
Widget recentCarousel() {
  return _authz(
    lib.ScopeLibrary.fake(
      _scrolling(Recent(mimex.video)),
      recent: lib.APIRecent.fake(latest: _recentMany),
    ),
  );
}

// tap a card (highlight should activate), drag horizontally, try vertical drags on the carousel.
@Preview(name: 'Discovery - Recommendations carousel', wrapper: wrapper)
Widget recommendationsCarousel() {
  return _authz(
    lib.ScopeLibrary.fake(
      _scrolling(Recommendations(mimex.video)),
      recommendations: lib.APIRecommendations.fake(
        latest: libfake.recommendations.returning(
          List.generate(20, (i) => libfake.known.zero()..id = faker.uuid.Int(i)),
        ),
      ),
    ),
  );
}
