import 'package:material_ui/material_ui.dart';
import 'package:flutter/widget_previews.dart';
import 'package:faker/faker.dart';
import 'package:retrovibed/fakerx.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/mimex.dart' as mimex;
import 'content.display.dart';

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

@Preview(name: 'Community Content Display')
Widget recent() {
  return authn.AuthzCache<authn.AuthzMeta>(
    CommunityContentDisplay(mimex.video, latest: latest),
    current: (context, {host}) => meta.authz.fake(),
  );
}
