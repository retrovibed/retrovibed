import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/filesystem/api.dart' as api;
import 'package:retrovibed/filesystem/api.scope.dart';
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;

// names a new directory inside parent. presented as a modal from the tray menu, beside the
// other actions that add content, rather than as a permanent row.
class DirectoryCreate extends StatefulWidget {
  final String parent;
  final void Function(media.Media created) onCreated;
  final VoidCallback onCancel;

  const DirectoryCreate({
    super.key,
    required this.parent,
    required this.onCreated,
    required this.onCancel,
  });

  @override
  State<StatefulWidget> createState() => _DirectoryCreate();
}

class _DirectoryCreate extends State<DirectoryCreate> with ds.Stateful, ds.LoadingState {
  final _name = TextEditingController();

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> submit() {
    final name = _name.text.trim();
    if (name.isEmpty) return Future.value();

    return httpx
        .withRetry(
          () => context.apifilesystem.create(
            api.FilesystemCreateRequest(name: name, directoryId: widget.parent),
            options: [context.authz.meta.request],
          ),
        )
        .then((v) => widget.onCreated(v.media))
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unauthorized(cause, onTap: () => this.cause = ds.Cause.zero);
          });
        }, test: httpx.ErrorsTest.unauthorized)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return ds.Card(
      leading: [
        ds.Heading(
          const Text("new folder"),
          trailing: [
            IconButton(icon: const Icon(Icons.close), onPressed: widget.onCancel),
          ],
        ),
      ],
      forms.Container(
        forms.Field(
          padding: defaults.padding,
          cause: cause,
          input: TextField(
            autofocus: true,
            controller: _name,
            decoration: InputDecoration(hintText: "name", icon: Icon(mimex.icofolder)),
            onSubmitted: (_) => submit(),
            onChanged: (_) => setState(() {}),
          ),
          trailing: [
            ds.LoadingIconButton(
              disabled: _name.text.isEmpty,
              onPressed: submit,
              icon: const Icon(Icons.check),
            ),
          ],
        ),
      ),
    );
  }
}
