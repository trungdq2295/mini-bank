# Run by .github/workflows/deploy.yml against the deployed stack.
Feature: smoke test of a deploy

  Scenario: billing is up
    Then the billing service is healthy

  Scenario: money moves through the bank and billing
    Given a customer "Smoke" with balance ₫100,000
    When Smoke deposits ₫50,000
    And Smoke pays a bill of ₫30,000
    Then Smoke's balance is ₫120,000
