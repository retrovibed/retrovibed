import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import './api.dart' as api;
import './environment.editor.dart';

class ListRow extends StatelessWidget {
  final api.Plugin current;
  final void Function(api.Plugin deleted) onDelete;
  final void Function(api.Plugin updated) onChange;

  const ListRow(this.current, {super.key, this.onDelete = ds.fnNoop, this.onChange = ds.fnNoop});

  @override
  Widget build(BuildContext context) {
    return ds.TableRow(
      key: ValueKey(current.id),
      expanded: EnvironmentEditor.future(
        current.id,
        api.environment.get(
          current.id,
          options: [authn.request(authn.AuthzCache.meta(context))],
        ),
        onChange: (content) {
          httpx
              .withRetry(
                () => api.environment.update(
                  current.id,
                  content,
                  options: [authn.request(authn.AuthzCache.meta(context))],
                ),
              )
              .catchError((cause) {
                print("failed to update plugin environment ${cause}");
                return content;
              });
        },
        actions: [
          ds.LoadingIconButton.delete(
            tooltip: "delete plugin",
            onPressed: () => ds.modals.asyncfn(
              context,
              ds.Confirmation.dangerous(
                content: Text('Delete ${current.name}?'),
                onConfirm: (ctx) => httpx
                    .withRetry(
                      () => api.plugins.delete(
                        current.id,
                        options: [authn.request(authn.AuthzCache.meta(ctx))],
                      ),
                    )
                    .then((_) {
                      onDelete(current);
                    }),
              ),
            ),
          ),
        ],
      ),
      [
        Expanded(
          child: Text(
            current.name,
            overflow: TextOverflow.ellipsis,
            maxLines: 1,
          ),
        ),
        Text(ds.bytesx(current.size.toInt()).toIEC600272Format()),
        // enabled plugins are searched, disabled ones stay installed and listed.
        ds.IconCheckmark(
          !current.disabled,
          onTap: () => httpx
              .withRetry(
                () => api.plugins.update(
                  current.id,
                  current.deepCopy()..disabled = !current.disabled,
                  options: [authn.request(authn.AuthzCache.meta(context))],
                ),
              )
              .then((resp) => onChange(resp.plugin)),
        ),
      ],
    );
  }
}
