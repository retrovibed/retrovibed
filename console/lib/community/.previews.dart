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
import 'api.dev.dart' as apifake;
import 'api.scope.dart';

Widget wrapper(Widget child) {
  return MaterialApp(home: Material(child: child));
}

@Preview(name: 'Community Content Display')
Widget recent() {
  return authn.AuthzCache<authn.AuthzMeta>(
    ScopeCommunity.fake(CommunityContentDisplay(community: apifake.data.community())),
    current: (context, {host}) => meta.authz.fake(),
  );
}
