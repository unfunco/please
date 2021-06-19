Feature: please

  Scenario: executed with a basic configuration
    Given I have the config:
      """
      tasks:
        say:
          hello:
            steps:
            - echo "Hello, world!"
      """
    When I run please say hello
    Then I should see:
      """
      Hello, world!
      """
    And please should exit successfully

  Scenario: please executed with an exotic config and no arguments
    Given I have the config:
      """
      tasks:
        quote:
          björk:
            steps:
            - exec: echo "I'm no fucking Buddhist, but this is enlightenment."
      """
    When I run please quote björk
    Then I should see:
      """
      I'm no fucking Buddhist, but this is enlightenment.
      """
    And please should exit successfully
