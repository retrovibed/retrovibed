import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authz.dart' as authz;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn/developer.mode.dart';
import 'package:retrovibed/authn/login.dart';

export 'authn/authenticated.dart';
export 'authn/login.dart';
export 'authn/cache.dart';
export 'authn/authz.context.dart';
export 'authn/attribution.cache.dart';
export 'authn/api.dart';
export 'authn/developer.mode.dart';
export 'authn/endpoint.dart';
export 'authn/authed.endpoint.dart';
export 'authn/local.only.guard.dart';

Future<String> bearer<T>(authz.Cached<T> c) {
  return c.auto().then((v) => v.bearer.isNotEmpty ? "bearer ${v.bearer}" : "");
}

httpx.Option request<T>(authz.Cached<T> c) {
  return httpx.Request.bearer(() => bearer(c));
}

DeveloperMode developer(BuildContext context) {
  return Login.cached(context).flags;
}
