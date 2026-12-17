import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/community/api.dart';
import 'package:retrovibed/community/api.scope.dart';
import 'package:retrovibed/authn.dart' as authn;

class ResyncButton extends StatelessWidget {
  final Community community;
  final void Function(Community)? onResynced;

  const ResyncButton({
    super.key,
    required this.community,
    this.onResynced,
  });

  @override
  Widget build(BuildContext context) {
    return ds.LoadingIconButton.refresh(
      tooltip: 'Resync Community',
      help: ds.Hint(const Text("refetch metadata and latest published content from the source")),
      onPressed: () {
        final auth = [context.authz.meta.request];
        return httpx.withRetry(() => context.apicommunity.communities.resync(community.id, options: auth)).then((resp) {
          onResynced?.call(resp.community);
        });
      },
    );
  }
}
