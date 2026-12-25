mock_provider "codemie" {}

variables {
  name = "Category validation example"
}

run "omitted_categories" {
  command = plan

  variables {
    strict_category_validation = true
  }
}

run "empty_categories" {
  command = plan

  variables {
    categories                 = []
    strict_category_validation = true
  }
}

run "three_known_categories" {
  command = plan

  variables {
    categories                 = ["devops", "engineering", "quality-assurance"]
    strict_category_validation = true
  }
}

run "reject_more_than_three" {
  command = plan

  variables {
    categories = ["devops", "engineering", "quality-assurance", "training"]
  }

  expect_failures = [var.categories]
}

run "reject_misspelled_id_in_strict_mode" {
  command = plan

  variables {
    categories                 = ["DevOps"]
    strict_category_validation = true
  }

  expect_failures = [codemie_assistant.this]
}

run "accept_declared_custom_id_in_strict_mode" {
  command = plan

  variables {
    categories                 = ["custom-category"]
    strict_category_validation = true
    additional_category_ids    = ["custom-category"]
  }
}

run "accept_custom_id_by_default" {
  command = plan

  variables {
    categories = ["custom-category"]
  }
}