import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { useIncidentCollaborationSession } from "../collaboration/IncidentCollaborationSession";
import type { ExtensionAvailabilityController } from "../extensions/extensionAvailability";
import {
  networkFlowActivityProfileId,
  networkFlowRouteFamily,
} from "../extensions/extensionWorkspaceIdentities";
import {
  NetworkFlowTableController,
  type TableTransport,
} from "./NetworkFlowTableController";
import {
  listNetworkFlowTables,
  submitNetworkFlowTableMutation,
} from "./networkFlowClient";
import {
  interpretNetworkFlowCollaborationEvent,
  type NetworkFlowExtensionResourceChange,
} from "./networkFlowCollaborationInterpreter";
import type { TableAuthority } from "./networkFlowTableOperation";

/** Mounted by the workbook, so switching surfaces never owns mutation lifetime. */
export function useNetworkFlowTableOwner(options: {
  readonly availability: ExtensionAvailabilityController;
  readonly apiBase: string | undefined;
  readonly incidentId: string;
  readonly actorId: string | null;
  readonly sessionIdentity: string | null;
  readonly role: string | null;
  readonly open: boolean;
  /**
   * The incident's authorization is uncertain (Core 03 REQ-03-100): protected
   * presentation is concealed and nothing dispatches until an observation
   * settles, as while the workspace is unavailable, and retained work stays.
   */
  readonly suspended: boolean;
  readonly onMutationAdmitted: () => void;
  readonly onLocalChange: (change: NetworkFlowExtensionResourceChange) => void;
}): NetworkFlowTableController {
  const collaboration = useIncidentCollaborationSession();
  const [controller] = useState(() => new NetworkFlowTableController());
  const current = useRef(options);
  current.current = options;
  const transport = useMemo<TableTransport>(
    () => ({
      list: (signal) =>
        listNetworkFlowTables({
          availability: options.availability,
          apiBase: options.apiBase,
          incidentId: options.incidentId,
          signal,
        }),
      submit: (attempt, signal, authorizeDispatch) =>
        submitNetworkFlowTableMutation({
          availability: options.availability,
          apiBase: options.apiBase,
          attempt,
          signal,
          authorizeDispatch,
        }),
    }),
    [options.availability, options.apiBase, options.incidentId],
  );
  useLayoutEffect(() => {
    const authority = (): TableAuthority => {
      const value = current.current;
      return {
        incidentId: value.incidentId,
        actorId: value.actorId,
        sessionIdentity: value.sessionIdentity,
        profileAvailable: value.availability.isRouteAvailable(
          networkFlowActivityProfileId,
          networkFlowRouteFamily,
        ),
        role: value.role,
        open: value.open,
        available:
          !value.suspended &&
          value.sessionIdentity !== null &&
          value.availability.isRenderable({
            extensionProfileId: networkFlowActivityProfileId,
            workspaceKey: "network_analysis",
          }) &&
          value.availability.isRouteAvailable(
            networkFlowActivityProfileId,
            networkFlowRouteFamily,
          ),
        availabilityTag: value.availability.authorityTag(),
      };
    };
    controller.bind(
      transport,
      authority,
      (change) => current.current.onLocalChange(change),
      () => current.current.onMutationAdmitted(),
    );
  });
  useLayoutEffect(
    () =>
      collaboration.subscribe((event) => {
        const change = interpretNetworkFlowCollaborationEvent(event);
        if (change !== null) {
          void controller.onResourceChange(change);
        } else if (event.kind === "reset_required") {
          void controller
            .onResourceChange({
              resourceKind: "*",
              resourceId: "*",
              changeKind: "invalidate",
              reasonCode: event.reason,
            })
            .then(() => collaboration.completeReset(event.generation));
        }
      }),
    [collaboration, controller],
  );
  useLayoutEffect(
    () =>
      options.availability.subscribeAuthority(() =>
        controller.revalidateAuthority(),
      ),
    [controller, options.availability],
  );
  useLayoutEffect(() => () => controller.dispose(), [controller]);
  return controller;
}
