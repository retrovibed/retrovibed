import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/profiles.dart' as profiles;
import 'package:retrovibed/httpx.dart' as httpx;

class CreateInlined extends StatefulWidget {
  final ds.AsyncVoidCallback onClose;
  final Future<meta.Profile> Function(meta.Profile)? onCreated;

  const CreateInlined({super.key, required this.onClose, this.onCreated});

  @override
  State<CreateInlined> createState() => _CreateInlinedState();
}

class _CreateInlinedState extends State<CreateInlined> with ds.Stateful, ds.LoadingState {
  meta.Profile _profile = meta.Profile();
  meta.Token _token = meta.Token()..libraryRead = true;
  String _publicKey = '';

  @override
  void initState() {
    super.initState();
    loading = false;
  }

  Future<void> _submit() {
    if (_publicKey.isEmpty) {
      setState(
        () => cause = ds.errors.cause.text(
          "Public key is required",
          onTap: () => this.cause = ds.Cause.zero,
        ),
      );
      return Future.value();
    }

    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });

    final request = meta.ProfileCreateRequest()
      ..profile = _profile
      ..publicKey = _publicKey;

    return httpx
        .withRetry(
          () => context.apimeta.profiles.create(request, options: [context.authz.meta.request]).then((v) {
            return httpx.withRetry(
              () => context.apimeta.authz
                  .grant(
                    v.profile.id,
                    _token,
                    options: [context.authz.meta.request],
                  )
                  .then((_) => v.profile),
            );
          }),
        )
        .then((profile) {
          setState(() => loading = false);
          widget.onCreated?.call(profile);
          widget.onClose();
        })
        .catchError((e) {
          setState(() {
            cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);

    return ds.loading.Guard(
      loading: loading,
      cause: cause,
      ds.Container(
        padding: defaults.padding,
        margin: defaults.margin,
        Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            profiles.Create(
              _profile,
              _publicKey,
              _token,
              onChange: (profile, key, token) => setState(() {
                _profile = profile;
                _publicKey = key;
                _token = token;
              }),
            ),
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              spacing: defaults.spacing,
              children: [
                ds.LoadingButton(Text("Cancel"), onPressed: widget.onClose),
                ds.LoadingButton(Text("Add"), onPressed: _submit),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
