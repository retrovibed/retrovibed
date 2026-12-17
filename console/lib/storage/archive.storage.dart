import 'package:material_ui/material_ui.dart';
import 'api.scope.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/quotas.dart' as quotas;

class ArchiveStorage extends StatelessWidget {
  const ArchiveStorage({super.key});

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    final authz = context.session.request;
    return ds.Container(
      padding: defaults.padding,
      quotas.Typography.future(
        context.apisettings.quotas.get(quotas.Storage.sku, options: [authz]).then((v) => v.quota),
      ),
    );
  }
}
