import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/billing/api.scope.dart';

class CancellationButton extends StatelessWidget {
  static Future<void> noopidentitydelete({List<httpx.Option> options = const []}) => Future.value();
  final Future<void> Function({List<httpx.Option> options}) apiidentitydelete;
  const CancellationButton({
    super.key,
    this.apiidentitydelete = noopidentitydelete,
  });

  @override
  Widget build(BuildContext context) {
    // resolved before the confirmation opens, since modals sit outside the scope.
    final apibillingdelete = context.apibilling.delete;
    final Future<void> Function() deleteaccount = () =>
        apibillingdelete(
          options: [context.authz.cloud.request],
        ).then((_) {
          context.session.logout();
        });

    final Future<void> Function() deleteidentity = () =>
        apiidentitydelete(
          options: [context.authz.cloud.request],
        ).then((_) {
          context.session.logout();
        });

    return ds.LoadingIconButton.delete(
      tooltip: 'Delete Account',
      help: ds.Hint(const Text('permanently remove this account')),
      onPressed: () => ds.modals.asyncfn<void>(
        context,
        (completion) => ds.Confirmation.yesNo(
          content: const Text(
            'Are you sure you want to delete your account? This action cannot be undone.',
          ),
          onConfirm: (_) {
            final pending = context.authz.meta.token.billingModify ? deleteaccount() : deleteidentity();
            pending.then((_) => completion.complete()).catchError(completion.completeError);
          },
          onCancel: (_) => completion.complete(),
        ),
      ),
    );
  }
}
