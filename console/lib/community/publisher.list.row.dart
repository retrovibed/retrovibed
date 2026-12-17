import 'package:material_ui/material_ui.dart';
import 'package:path/path.dart' as p;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/ddisc/plugin/environment.editor.dart';
import 'api.dart' as api;
import 'api.scope.dart';
import './publisher.details.dart';

class PublisherRow extends StatelessWidget {
  final api.PluginPublisher current;
  final void Function(api.PluginPublisher deleted) onDelete;
  final void Function(api.PluginPublisher cloned) onClone;
  final void Function(api.PluginPublisher updated) onChange;

  const PublisherRow(
    this.current, {
    super.key,
    this.onDelete = ds.fnNoop,
    this.onClone = ds.fnNoop,
    this.onChange = ds.fnNoop,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return ds.TableRow(
      key: ValueKey(current.id),
      expanded: ds.Container(
        padding: defaults.padding,
        decoration: BoxDecoration(color: theme.colorScheme.surfaceContainerLow),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: defaults.spacing,
          children: [
            PublisherDetails(
              current,
              onChange: onChange,
              actions: [
                IconButton(
                  icon: const Icon(Icons.copy_outlined),
                  tooltip: 'clone this plugin into a second configuration',
                  onPressed: () {
                    context.apicommunity.publishers
                        .clone(
                          current.id,
                          options: [context.authz.meta.request],
                        )
                        .then((created) => onClone(created.publisher));
                  },
                ),
                IconButton(
                  icon: const Icon(Icons.delete_outline),
                  onPressed: () {
                    final modal = ds.modals.of(context);
                    // the modal sits outside the scope, so resolve the call before opening it.
                    final delete = context.apicommunity.publishers.delete;
                    modal?.push(
                      ds.Confirmation.yesNo(
                        content: Text('Delete ${p.basename(current.path)}?'),
                        onCancel: (_) => modal.push(null),
                        onConfirm: (_) {
                          delete(
                            current.id,
                            options: [context.authz.meta.request],
                          ).then((_) {
                            modal.push(null);
                            onDelete(current);
                          });
                        },
                      ),
                    );
                  },
                ),
              ],
            ),
            // the same editor the search plugin list uses; the endpoint merges the
            // plugin's own declaration of the variables it understands over the
            // saved values, so a publisher nobody wrote a settings screen for
            // still renders a populated form.
            EnvironmentEditor.future(
              current.id,
              context.apicommunity.environment.get(
                current.id,
                options: [context.authz.meta.request],
              ),
              onChange: (content) {
                httpx
                    .withRetry(
                      () => context.apicommunity.environment.update(
                        current.id,
                        content,
                        options: [context.authz.meta.request],
                      ),
                    )
                    .catchError((cause) {
                      print("failed to update publisher environment ${cause}");
                      return content;
                    });
              },
            ),
          ],
        ),
      ),
      [
        Expanded(
          child: Text(
            current.description.isNotEmpty ? current.description : p.basename(current.path),
            overflow: TextOverflow.ellipsis,
            maxLines: 1,
          ),
        ),
      ],
    );
  }
}
