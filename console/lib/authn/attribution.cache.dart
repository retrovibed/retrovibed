import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/billing/api.dart' as billing;
import 'package:retrovibed/httpx.dart' as httpx;
import 'authenticated.dart';

typedef FnAttribution = Future<billing.AttributionTokenResponse> Function({List<httpx.Option> options});

// memoizes the attribution token of the signed in identity.
class AttributionCache extends StatefulWidget {
  final Widget child;
  final FnAttribution apibillingattribution;

  const AttributionCache(
    this.child, {
    Key? key,
    this.apibillingattribution = billing.attribution,
  }) : super(key: key);

  static _AttributionCache of(BuildContext context) {
    return context.findAncestorStateOfType<_AttributionCache>() ?? _AttributionCache();
  }

  static Future<String> token(BuildContext context) {
    return of(context)._token();
  }

  @override
  State<AttributionCache> createState() => _AttributionCache();
}

class _AttributionCache extends State<AttributionCache> {
  String? _attribution;

  Future<String> _token() {
    return httpx
        .withRetry(
          () => widget.apibillingattribution(options: [Authenticated.bearer(context)]),
        )
        .then((v) => _attribution ??= v.token);
  }

  @override
  Widget build(BuildContext context) {
    return widget.child;
  }
}
