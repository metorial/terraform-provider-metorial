import { defineConfig } from '@metorial/iac';

export default defineConfig(m => {
  // How Metorial reaches GitHub

  let credentials = m.providerAuthCredentials('github', {
    providerId: 'github', // slug or ID
    authMethod: 'oauth',
    name: 'Acme GitHub App',
    clientId: 'Iv1.0123456789abcdef',
    clientSecret: m.secret('github_client_secret'), // never in state
    clientSecretVersion: 1, // raise it to send a new secret
    scopes: ['repo', 'read:org']
  });

  let github = m.provider('github', {
    providerId: 'github',
    name: 'GitHub',
    authMethod: 'oauth',
    authCredentialsId: credentials.id,
    toolFilters: [{ type: 'tool_regex', pattern: '^(get|list|search)_' }]
  });

  // What people are offered

  let connector = m.connector('github', {
    name: 'GitHub',
    description: 'Read issues, pull requests and code.',
    providerIds: [github.id],
    flow: {
      middleware: [
        { redactSecrets: { direction: 'both', secrets: true, pii: true, action: 'mask' } }
      ],
      everyone: {
        middleware: [
          { filterTools: { show: [{ type: 'tool_annotation', annotation: 'read_only' }] } }
        ]
      },
      audiences: [
        {
          key: 'engineering',
          name: 'Engineering',
          middleware: [
            {
              rateLimit: { scope: 'consumer', limit: 120, windowSeconds: 60 },
              onError: { rateLimited: { message: 'Slow down: {{error.message}}.' } }
            }
          ]
        }
      ]
    }
  });

  let skillGroup = m.skillGroup('engineering', {
    name: 'Engineering',
    skillIds: [m.data.skill('code_review', { slug: 'code-review-x7k2p' }).id]
  });

  let plugin = m.skillPlugin('engineering', {
    name: 'Engineering',
    skillGroupId: skillGroup.id
  });

  let marketplace = m.skillMarketplace('internal', { name: 'Acme Internal' });

  m.skillMarketplacePlugin('engineering', {
    skillMarketplaceId: marketplace.id,
    skillPluginId: plugin.id
  });

  // Who gets it

  let portal = m.portal('main', { name: 'Acme' });
  let engineering = m.consumerGroup('engineering', {
    portalId: portal.id,
    name: 'Engineering'
  });
  let access = { portalId: portal.id, consumerGroupId: engineering.id };

  m.portalAccess('github', { ...access, connectorId: connector.id });
  m.portalAccess('skills', { ...access, skillGroupId: skillGroup.id, permission: 'write' });
  m.portalAccess('marketplace', {
    ...access,
    skillMarketplaceId: marketplace.id,
    permission: 'read'
  });

  m.connectorAudienceGrant('engineering', {
    connectorId: connector.id,
    audienceId: connector.audienceIds.engineering,
    consumerGroupId: engineering.id
  });
});
