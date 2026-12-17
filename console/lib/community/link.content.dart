import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/billing/api.scope.dart';
import 'package:retrovibed/community/api.scope.dart';
import 'package:retrovibed/community/community.pb.dart';

Future<void> handleSubscribeAction(BuildContext context, Community community, String attribution) {
  final auth = [context.authz.meta.request];
  context.apibilling.consumeAttribution(attribution, options: [context.session.request]).ignore();
  return httpx.withRetry(() => context.apicommunity.communities.subscribe(community.id, options: auth));
}
