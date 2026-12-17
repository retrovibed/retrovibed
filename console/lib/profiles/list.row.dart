import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import './edit.dart';
import './authz.meta.edit.dart';
import './typography.dart' as typo;

class ListRow extends StatelessWidget {
  final meta.Profile current;
  final void Function(meta.Profile upd) onChange;

  const ListRow(
    this.current, {
    super.key,
    this.onChange = ds.fnNoop,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final apimeta = context.apimeta;

    return ds.TableRow.single(
      typo.Typography(
        current,
        onChange: (pending) {
          pending.then((v) => onChange(v));
        },
      ),
      expanded: Container(
        padding: theme.buttonTheme.padding,
        child: Wrap(
          children: [
            Edit(
              current,
              onChange: (u, _) {
                apimeta.profiles
                    .update(
                      meta.ProfileUpdateRequest(profile: u),
                      options: [context.authz.meta.request],
                    )
                    .then((resp) {
                      onChange(resp.profile);
                    });
              },
            ),
            AuthzMetaEdit.future(
              () => httpx.withRetry(
                () => apimeta.authz
                    .get(
                      current.id,
                      options: [context.authz.meta.request],
                    )
                    .then((v) => v.token),
              ),
              onChange: (t) {
                apimeta.authz.grant(current.id, t, options: [context.authz.meta.request]).then((_) {
                  onChange(current);
                });
              },
            ),
          ],
        ),
      ),
    );
  }
}
