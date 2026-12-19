import 'package:material_ui/material_ui.dart';

import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/authz.dart' as authz;
import './authz.permission.row.dart';

class AuthzMetaEdit extends StatelessWidget {
  final meta.Token current;
  final Function(meta.Token)? onChange;

  const AuthzMetaEdit(this.current, {super.key, this.onChange});

  static final meta.Token _zerotoken = meta.Token();
  static Widget future(
    Future<meta.Token> Function() pending, {
    Function(meta.Token)? onChange,
  }) {
    return ds.build((context) {
      return ds.future(_zerotoken, pending(), (snapshot) {
        return ds.errors.Boundary(
          AuthzMetaEdit(snapshot.data ?? meta.Token(), onChange: onChange),
          cause: snapshot.hasError ? ds.errors.cause.unknown(snapshot.error!) : ds.Cause.zero,
        );
      });
    });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return ValueListenableBuilder<authz.Bearer<meta.Token>>(
      valueListenable: context.authz.meta.changed,
      builder: (context, bearer, _) => ds.GuardedMask(
        protected: !bearer.token.usermanagement,
        child: Wrap(
          spacing: defaults.spacing,
          runSpacing: defaults.spacing,
          alignment: WrapAlignment.start,
          children: [
            AuthzPermissionRow(
              "User Management",
              description: "Can manage user access",
              value: current.usermanagement,
              onChanged: (v) => onChange?.call(current..usermanagement = v),
            ),
            AuthzPermissionRow(
              "Remote Control",
              description: "Can connect to and drive another device's playback",
              value: current.remoteControl,
              onChanged: (v) => onChange?.call(current..remoteControl = v),
            ),
            AuthzPermissionRow(
              "Library Read",
              description: "Can view library content",
              value: current.libraryRead,
              onChanged: (v) => onChange?.call(current..libraryRead = v),
            ),
            AuthzPermissionRow(
              "Library Modify",
              description: "Can modify library content",
              value: current.libraryModify,
              onChanged: (v) => onChange?.call(current..libraryModify = v),
            ),
            AuthzPermissionRow(
              "Community Modify",
              description: "Can modify community content",
              value: current.communityModify,
              onChanged: (v) => onChange?.call(current..communityModify = v),
            ),
            AuthzPermissionRow(
              "Billing Read",
              description: "Can view billing information",
              value: current.billingRead,
              onChanged: (v) => onChange?.call(current..billingRead = v),
            ),
            AuthzPermissionRow(
              "Billing Modify",
              description: "Can modify billing settings",
              value: current.billingModify,
              onChanged: (v) => onChange?.call(current..billingModify = v),
            ),
          ],
        ),
      ),
    );
  }
}
