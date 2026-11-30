# Software Requirements Engineering
 
## Table of Contents
1. [What Software Requirements Engineering Means](#1-what-software-requirements-engineering-means)
2. [Functional vs Non-Functional Requirements](#2-functional-vs-non-functional-requirements)
3. [The Five Requirements Gathering Techniques](#3-the-five-requirements-gathering-techniques)
4. [Requirements Analysis](#4-requirements-analysis)
5. [Software Requirements Specification (SRS)](#5-software-requirements-specification-srs)
6. [User Stories and Acceptance Criteria](#6-user-stories-and-acceptance-criteria)
7. [Use Cases](#7-use-cases)
8. [Examples of Requirements for an Employee Management System](#8-examples-of-requirements-for-an-employee-management-system)
---
 
## 1. What Software Requirements Engineering Means
 
**Software Requirements Engineering (RE)** is the systematic process of discovering, documenting, analyzing, validating, and managing the needs that a software system must satisfy. It answers the question: *"What should the system do, and under what constraints?"*
 
Its main activities are:
 
| Activity | Description |
|----------|-------------|
| **Elicitation** | Gathering needs from stakeholders (users, customers, managers, regulators). |
| **Analysis** | Examining requirements for clarity, conflicts, feasibility, and priority. |
| **Specification** | Documenting requirements in a clear, agreed format (e.g., an SRS). |
| **Validation** | Confirming with stakeholders that the requirements reflect what they actually want. |
| **Management** | Tracking and controlling changes to requirements throughout the project. |
 
**Why it matters:** Poorly defined requirements are one of the leading causes of project failure, budget overruns, and rework. Good requirements give the whole team a shared understanding and a basis for design, testing, and acceptance.
 
---
 
## 2. Functional vs Non-Functional Requirements
 
| Aspect | Functional Requirements | Non-Functional Requirements |
|--------|------------------------|-----------------------------|
| **Definition** | Describe *what* the system must do: its features and behaviors. | Describe *how well* the system must perform: its quality attributes and constraints. |
| **Focus** | Specific functions, tasks, and user interactions. | Performance, security, usability, reliability, scalability, etc. |
| **Example** | "The system shall allow HR to add a new employee record." | "The system shall load any page in under 3 seconds." |
| **Testing** | Verified through functional testing (does the feature work?). | Verified through performance, security, usability, and load testing. |
| **Source** | Mainly from users and business processes. | Mainly from technical constraints, standards, and quality expectations. |
 
---
 
## 3. The Five Requirements Gathering Techniques
 
### 1. Interviews
One-on-one or small-group conversations with stakeholders to explore their needs in depth.
- **Strengths:** Detailed, allows follow-up questions.
- **Limitations:** Time-consuming; results depend on interviewer skill.
### 2. Questionnaires and Surveys
Structured sets of questions distributed to many people.
- **Strengths:** Reaches a large audience quickly and cheaply; easy to analyze.
- **Limitations:** Limited depth; no opportunity for real-time clarification.
### 3. Observation (Job Shadowing)
Watching users perform their work in their real environment.
- **Strengths:** Reveals actual behavior and hidden needs users may not mention.
- **Limitations:** Time-intensive; people may behave differently when watched.
### 4. Workshops and Brainstorming (JAD Sessions)
Facilitated group sessions where stakeholders and the project team collaborate to define and prioritize requirements.
- **Strengths:** Builds consensus and resolves conflicts quickly.
- **Limitations:** Hard to schedule; dominant voices may overshadow others.
### 5. Document Analysis
Reviewing existing material such as business process documents, forms, reports, manuals, and legacy system documentation.
- **Strengths:** Provides background without taking up stakeholders' time.
- **Limitations:** Documents may be outdated or incomplete.
> **Note:** Prototyping is another common technique, where a mock-up is shown to users to draw out feedback.
 
---
 
## 4. Requirements Analysis
 
**Requirements Analysis** is the stage where gathered requirements are examined, refined, and organized so that they are ready for specification and design.
 
### Key Activities
- **Classification:** Separating functional, non-functional, and constraint requirements.
- **Conflict resolution:** Resolving contradictions between stakeholders' needs.
- **Feasibility analysis:** Checking whether requirements are achievable technically, financially, and within the schedule.
- **Prioritization:** Ranking requirements (e.g., using **MoSCoW**: Must have, Should have, Could have, Won't have).
- **Modeling:** Representing requirements visually using use case diagrams, data flow diagrams, entity-relationship diagrams, and activity diagrams.
### Qualities of a Good Requirement
A good requirement is:
- **Clear and unambiguous**: only one possible interpretation.
- **Complete**: nothing essential is missing.
- **Consistent**: does not contradict other requirements.
- **Testable (verifiable)**: it can be proven met or not met.
- **Feasible**: achievable within constraints.
- **Traceable**: can be linked to its source and to design and test items.
---
 
## 5. Software Requirements Specification (SRS)
 
The **SRS** is a formal document that describes the complete behavior and constraints of the software to be built. It serves as the agreement between stakeholders and the development team, and as the foundation for design, development, and testing.
 
### Typical Structure (based on IEEE 830 / ISO 29148)
 
| Section | Contents |
|---------|----------|
| **1. Introduction** | Purpose, scope, definitions and acronyms, references, overview. |
| **2. Overall Description** | Product perspective, product functions, user classes and characteristics, operating environment, assumptions and dependencies. |
| **3. Specific Requirements** | Functional requirements, external interface requirements, non-functional requirements (performance, security, reliability, etc.). |
| **4. Appendices** | Supporting models, glossary, and supplementary information. |
 
### Benefits
- Gives all parties a shared understanding.
- Reduces development rework and cost.
- Provides a baseline for testing and acceptance.
- Supports project estimation and change control.
---
 
## 6. User Stories and Acceptance Criteria
 
### User Stories
A **user story** is a short, informal description of a feature from the end user's perspective, commonly used in Agile projects.
 
**Format:**
> As a **[type of user]**, I want **[a goal]**, so that **[a benefit]**.
 
**Good user stories follow INVEST:** Independent, Negotiable, Valuable, Estimable, Small, Testable.
 
### Acceptance Criteria
**Acceptance criteria** are the specific conditions a user story must meet to be considered complete. They remove ambiguity and drive testing.
 
**Common formats:**
- A checklist of conditions, or
- **Given / When / Then** (Gherkin style):
  - **Given** a starting context,
  - **When** an action happens,
  - **Then** an expected outcome occurs.
### Example
 
**User Story:** As an employee, I want to request leave online, so that I do not have to submit paper forms.
 
**Acceptance Criteria:**
- Given I am logged in, when I select dates and a leave type and submit, then the request is saved with the status "Pending".
- Given I submit a request, then my manager receives a notification.
- Given I request more days than my balance allows, then the system displays an error and does not submit the request.
---
 
## 7. Use Cases
 
A **use case** describes how a user (called an **actor**) interacts with the system to achieve a specific goal, written as a sequence of steps. Use cases capture functional requirements from the user's point of view and are often supported by a **use case diagram**.
 
### Components of a Use Case
 
| Component | Description |
|-----------|-------------|
| **Use Case Name** | A short verb-noun phrase (e.g., "Approve Leave Request"). |
| **Actor(s)** | The people or systems that interact with the system. |
| **Description** | A brief summary of the goal. |
| **Preconditions** | What must be true before the use case starts. |
| **Main (Basic) Flow** | The normal, successful sequence of steps. |
| **Alternative Flows / Exceptions** | Variations and error scenarios. |
| **Postconditions** | The state of the system after completion. |
 
### Example Use Case
 
| Field | Details |
|-------|---------|
| **Name** | Approve Leave Request |
| **Actor** | Manager |
| **Description** | A manager reviews and decides on an employee's leave request. |
| **Preconditions** | The manager is logged in and a leave request is pending. |
| **Main Flow** | 1. Manager opens the list of pending requests.<br>2. Manager selects a request.<br>3. System displays request details and the employee's leave balance.<br>4. Manager selects "Approve".<br>5. System updates the status to "Approved" and deducts the leave balance.<br>6. System notifies the employee. |
| **Alternative Flow** | 4a. Manager selects "Reject" and enters a reason; the system updates the status to "Rejected" and notifies the employee. |
| **Postconditions** | The request status is updated and the employee is notified. |
 
---
 
## 8. Examples of Requirements for an Employee Management System
 
### Functional Requirements
| ID | Requirement |
|----|-------------|
| FR-01 | The system shall allow HR administrators to add, view, update, and delete employee records. |
| FR-02 | The system shall allow employees to submit leave requests and managers to approve or reject them. |
| FR-03 | The system shall authenticate users and restrict access based on their role (Admin, Manager, Employee). |
 
### Non-Functional Requirements
| ID | Category | Requirement |
|----|----------|-------------|
| NFR-01 | Security | The system shall encrypt sensitive data (such as salaries and personal details) in storage and in transit. |
| NFR-02 | Performance | The system shall respond to user actions within 3 seconds under a load of 1,000 concurrent users. |
| NFR-03 | Availability | The system shall be available 99.5% of the time, with automated daily backups. |
 
### User Stories with Acceptance Criteria
 
**US-01:** As an HR administrator, I want to add a new employee profile, so that their details are recorded from day one.
- Required fields are validated before saving.
- A unique employee ID is generated automatically.
- A confirmation message is displayed after saving.
**US-02:** As an employee, I want to request annual leave online and track its status, so that I do not rely on paper forms or emails.
- I can select dates and a leave type.
- My manager is notified of the request.
- I can see whether my request is pending, approved, or rejected.
 
