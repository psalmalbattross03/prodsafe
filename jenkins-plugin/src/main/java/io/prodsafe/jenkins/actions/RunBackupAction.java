package io.prodsafe.jenkins.actions;

import hudson.Extension;
import hudson.model.RootAction;
import io.prodsafe.jenkins.service.BackupEngineClient;
import org.kohsuke.stapler.StaplerRequest;
import org.kohsuke.stapler.StaplerResponse;

import java.io.IOException;

@Extension
public class RunBackupAction implements RootAction {

    private final BackupEngineClient client = new BackupEngineClient();

    @Override
    public String getIconFileName() {
        return "clock.png";
    }

    @Override
    public String getDisplayName() {
        return "ProdSafe Backup";
    }

    @Override
    public String getUrlName() {
        return "prodsafe-backup";
    }

    /**
     * POST /prodsafe-backup/run
     */
    public void doRun(StaplerRequest req, StaplerResponse rsp) throws IOException {
        try {
            client.startBackup();
            rsp.sendRedirect(".");
        } catch (Exception e) {
            rsp.sendError(
                StaplerResponse.SC_INTERNAL_SERVER_ERROR,
                "Failed to start backup: " + e.getMessage()
            );
        }
    }

    /**
     * GET /prodsafe-backup/status
     */
    public void doStatus(StaplerRequest req, StaplerResponse rsp) throws IOException {
        rsp.setContentType("application/json");
        try {
            rsp.getWriter().write(client.getStatus());
        } catch (Exception e) {
            rsp.setStatus(StaplerResponse.SC_INTERNAL_SERVER_ERROR);
            rsp.getWriter().write(
                "{\"error\":\"Failed to fetch status: " + e.getMessage() + "\"}"
            );
        }
    }
}